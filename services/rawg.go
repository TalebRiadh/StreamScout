package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

var igdbClient = &http.Client{Timeout: 10 * time.Second}

type igdbGenre struct {
	Name string `json:"name"`
}

type igdbGame struct {
	Genres []igdbGenre `json:"genres"`
}

func fetchGenresFromIGDB(gameName string) []string {
	token, err := getAccessToken()
	if err != nil {
		log.Printf("[IGDB] token error for %q: %v", gameName, err)
		return nil
	}

	body := fmt.Sprintf(`fields genres.name; search "%s"; limit 1;`, strings.ReplaceAll(gameName, `"`, `'`))
	req, _ := http.NewRequest("POST", "https://api.igdb.com/v4/games", strings.NewReader(body))
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Accept", "application/json")

	resp, err := igdbClient.Do(req)
	if err != nil {
		log.Printf("[IGDB] request error for %q: %v", gameName, err)
		return nil
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		log.Printf("[IGDB] status %d for %q: %s", resp.StatusCode, gameName, string(respBody))
		return nil
	}

	var games []igdbGame
	if err := json.Unmarshal(respBody, &games); err != nil {
		log.Printf("[IGDB] parse error for %q: %v", gameName, err)
		return nil
	}

	if len(games) == 0 || len(games[0].Genres) == 0 {
		return nil
	}

	names := make([]string, len(games[0].Genres))
	for i, g := range games[0].Genres {
		names[i] = g.Name
	}

	log.Printf("[IGDB] %q → %s", gameName, strings.Join(names, ", "))
	return names
}
