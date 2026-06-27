package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"stream-scout/models"
	"stream-scout/services"
)

type TopGame struct {
	Name      string  `json:"name"`
	Viewers   int     `json:"viewers"`
	Streamers int     `json:"streamers"`
	Thumbnail string  `json:"thumbnail"`
	Score     float64 `json:"score"`
}

func TopGamesHandler(w http.ResponseWriter, r *http.Request) {
	services.Mu.RLock()
	defer services.Mu.RUnlock()

	games := make([]models.GameResult, len(services.Results))
	copy(games, services.Results)

	sort.Slice(games, func(i, j int) bool {
		return games[i].Score > games[j].Score
	})

	limit := 3
	if len(games) < limit {
		limit = len(games)
	}

	top := make([]TopGame, limit)
	for i := 0; i < limit; i++ {
		top[i] = TopGame{
			Name:      games[i].Name,
			Viewers:   games[i].Viewers,
			Streamers: games[i].Streamers,
			Thumbnail: games[i].Thumbnail,
			Score:     games[i].Score,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(top)
}

func TopGamesStreamHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch := services.DataUpdated.Subscribe()
	defer services.DataUpdated.Unsubscribe(ch)

	// send initial event immediately
	fmt.Fprintf(w, "event: refresh\ndata: {}\n\n")
	flusher.Flush()

	for {
		select {
		case <-ch:
			fmt.Fprintf(w, "event: refresh\ndata: {}\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
