package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"stream-scout/models"
)

const historyFile = "history.json"

func twitchClientID() string     { return os.Getenv("TWITCH_CLIENT_ID") }
func twitchClientSecret() string { return os.Getenv("TWITCH_CLIENT_SECRET") }

type OAuthResponse struct {
	AccessToken string `json:"access_token"`
}

var (
    Results []models.GameResult
    Mu      sync.RWMutex
)

type StreamsResponse struct {
	Data []models.Stream `json:"data"`
}

type TwitchResponse struct {
	Data []models.Game `json:"data"`
}

func getAccessToken() (string, error) {
	form := url.Values{}
	form.Add("client_id", twitchClientID())
	form.Add("client_secret", twitchClientSecret())
	form.Add("grant_type", "client_credentials")

	resp, err := http.PostForm("https://id.twitch.tv/oauth2/token", form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var data OAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	return data.AccessToken, nil
}

func fetchStreams(token string) ([]models.Stream, error) {
	req, _ := http.NewRequest(
		"GET",
		"https://api.twitch.tv/helix/streams?first=100",
		nil,
	)

	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data StreamsResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data.Data, nil
}

func loadHistory() map[string]int {
	data := make(map[string]int)

	file, err := os.ReadFile(historyFile)
	if err != nil {
		return data
	}

	var entries []models.HistoryEntry
	json.Unmarshal(file, &entries)

	for _, e := range entries {
		data[e.Name] = e.Viewers
	}

	return data
}
func getStreamsForGame(token, gameID string) ([]models.Stream, error) {
	url := "https://api.twitch.tv/helix/streams?game_id=" + gameID + "&first=100"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var streamsResp StreamsResponse
	json.Unmarshal(body, &streamsResp)
	return streamsResp.Data, nil
}

func FetchData() {
	history := loadHistory()

	// --- Fetch Twitch data ---
	token, err := getAccessToken()
	if err != nil {
		log.Println("Token error:", err)
		return
	}

	twitchGames, err := getTopGames(token)
	if err != nil {
		log.Println("Games error:", err)
		return
	}

	var newResults []models.GameResult

	for _, game := range twitchGames {
		streams, err := getStreamsForGame(token, game.ID)
		if err != nil {
			continue
		}

		totalViewers := 0
		languageCount := make(map[string]int)

		for _, s := range streams {
			totalViewers += s.ViewerCount
			languageCount[s.Language]++
		}

		streamerCount := len(streams)
		if streamerCount == 0 {
			continue
		}

		score := float64(totalViewers) / float64(streamerCount)

		thumbnail := replaceSize(game.BoxArt, "100", "140")

		mainLang := "unknown"
		maxCount := 0
		for lang, count := range languageCount {
			if count > maxCount {
				mainLang = lang
				maxCount = count
			}
		}

		isHot := totalViewers >= 200 && totalViewers <= 2000 &&
			streamerCount <= 8 && score >= 60

		trend := "→"
		if oldViewers, ok := history[game.Name]; ok {
			diff := totalViewers - oldViewers
			if diff > 100 {
				trend = "↑"
			} else if diff < -100 {
				trend = "↓"
			}
		}

		genres := GetGenres(game.Name)

		newResults = append(newResults, models.GameResult{
			Name:         game.Name,
			Category:     strings.Join(genres, ", "),
			Categories:   genres,
			Viewers:      totalViewers,
			Streamers:    streamerCount,
			Score:        score,
			Thumbnail:    thumbnail,
			MainLanguage: mainLang,
			IsHot:        isHot,
			Trend:        trend,
			Platform:     "Twitch",
		})
	}

	// Enrich missing categories via RAWG API
	gameNames := make([]string, len(newResults))
	for i, r := range newResults {
		gameNames[i] = r.Name
	}
	enrichCategories(gameNames)

	// Re-populate categories from enriched data
	for i := range newResults {
		genres := GetGenres(newResults[i].Name)
		if len(genres) > 0 {
			newResults[i].Category = strings.Join(genres, ", ")
			newResults[i].Categories = genres
		}
	}

	// --- Update results ---
	Mu.Lock()
	Results = newResults
	Mu.Unlock()

	log.Println("Total games found:", len(newResults))
	saveHistory(newResults)
	DataUpdated.Notify()
}

func FetchTwitchGame(name string) (*models.GameResult, error) {
	token, err := getAccessToken()
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.twitch.tv/helix/games?name=%s", name)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tr TwitchResponse
	json.NewDecoder(resp.Body).Decode(&tr)
	if len(tr.Data) == 0 {
		return nil, fmt.Errorf("game not found")
	}

	g := tr.Data[0]
	genres := GetGenres(g.Name)

	return &models.GameResult{
		ID:           g.ID,     // store the game ID
		Name:         g.Name,
		Category:     strings.Join(genres, ", "),
		Categories:   genres,
		Thumbnail:    replaceSize(g.BoxArt, "144", "192"),
		Viewers:      0,
		Streamers:    0,
		MainLanguage: "en",
		Score:        0,
		IsHot:        false,
		Platform:     "Twitch",
		Trend:        "",
	}, nil
}



func FetchFullTwitchGame(name string) (*models.GameResult, error) {
    g, err := FetchTwitchGame(name)
    if err != nil {
        return nil, err
    }

    // Fetch streams to get viewers & streamers
    token, err := getAccessToken()
    if err != nil {
        return nil, err
    }

    streams, err := getStreamsForGame(token, g.ID) // or use g.ID if you store it
    if err != nil {
        return g, nil // return basic info even if streams fail
    }

    totalViewers := 0
    languageCount := make(map[string]int)
    for _, s := range streams {
        totalViewers += s.ViewerCount
        languageCount[s.Language]++
    }

    streamerCount := len(streams)
    score := 0.0
    if streamerCount > 0 {
        score = float64(totalViewers) / float64(streamerCount)
    }

    mainLang := "unknown"
    maxCount := 0
    for lang, count := range languageCount {
        if count > maxCount {
            mainLang = lang
            maxCount = count
        }
    }

    g.Viewers = totalViewers
    g.Streamers = streamerCount
    g.Score = score
    g.MainLanguage = mainLang

    return g, nil
}


func replaceSize(url, w, h string) string {
	url = strings.ReplaceAll(url, "{width}", w)
	url = strings.ReplaceAll(url, "{height}", h)
	return url
}

func getTopGames(token string) ([]models.Game, error) {

	req, _ := http.NewRequest("GET", "https://api.twitch.tv/helix/games/top?first=50", nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var gamesResp models.GamesResponse
	json.Unmarshal(body, &gamesResp)
	return gamesResp.Data, nil
}

func StartDataRefresh(ctx context.Context, interval time.Duration) {
	FetchData()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			FetchData()
		case <-ctx.Done():
			log.Println("Stopping data refresh")
			return
		}
	}
}

func saveHistory(results []models.GameResult) {
	var entries []models.HistoryEntry

	for _, r := range results {
		entries = append(entries, models.HistoryEntry{
			Name:    r.Name,
			Viewers: r.Viewers,
		})
	}

	data, _ := json.MarshalIndent(entries, "", " ")
	os.WriteFile(historyFile, data, 0644)
}
