package handlers

import (
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"stream-scout/models"
	"stream-scout/services"
	"strings"
	"sync"
	"time"
)

var (
	Results []models.GameResult
	Mu      sync.RWMutex
	Tmpl    = template.Must(
		template.New("index.html").
			Funcs(template.FuncMap{
				"slug": GameNameString,
				"inc":  func(i int) int { return i + 1 },
			}).
			ParseFiles("templates/index.html"),
	)
)

func GameNameString(name string) string {
	slug := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(name, "'", ""), ":", ""), " ", "-"))
	return slug
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	services.Mu.RLock()
	defer services.Mu.RUnlock()

	sortField := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	search := strings.ToLower(r.URL.Query().Get("search"))
	langFilter := r.URL.Query().Get("lang")
	maxStreamersStr := r.URL.Query().Get("max_streamers")

	maxStreamers := 0
	if maxStreamersStr != "" {
		if val, err := strconv.Atoi(maxStreamersStr); err == nil {
			maxStreamers = val
		}
	}

	games := make([]models.GameResult, 0, len(services.Results))
	for _, g := range services.Results {
		// Apply filters directly here
		if langFilter != "" && g.MainLanguage != langFilter {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(g.Name), search) {
			continue
		}
		if maxStreamers > 0 && g.Streamers > maxStreamers {
			continue
		}
		games = append(games, g)
	}

	if search != "" {
		found := false
		for _, g := range games {
			if strings.EqualFold(g.Name, search) {
				found = true
				break
			}
		}
		if !found {
			game, err := services.FetchFullTwitchGame(search)
			if err == nil && game != nil {
				games = append(games, *game)
			}
		}
	}

	// Defaults
	if sortField == "" {
		sortField = "score"
	}
	if order == "" {
		order = "desc"
	}

	// Sorting
	sort.Slice(games, func(i, j int) bool {
		var less bool
		switch sortField {
		case "name":
			less = games[i].Name < games[j].Name
		case "viewers":
			less = games[i].Viewers < games[j].Viewers
		case "streamers":
			less = games[i].Streamers < games[j].Streamers
		default:
			less = games[i].Score < games[j].Score
		}
		if order == "desc" {
			return !less
		}
		return less
	})

	// Best & Hot games
	var best *models.GameResult
	var hotGames []models.GameResult

	if len(games) > 0 {
		best = &games[0]
	}

	for _, g := range games {
		if g.IsHot {
			hotGames = append(hotGames, g)
		}
	}

	now := time.Now().Format("15:04:05")

	data := models.PageData{
		TwitchGames:   games,
		Best:          best,
		Hot:           hotGames,
		HotCount:      len(hotGames),
		Sort:          sortField,
		Order:         order,
		Search:        search,
		MaxStreamers:  maxStreamers,
		Lang:          langFilter,
		LastUpdated:   now,
		ConnectedUser: getSession(r),
	}
	Tmpl.Execute(w, data)
}
