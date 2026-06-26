package models

type HistoryEntry struct {
	Name    string `json:"name"`
	Viewers int    `json:"viewers"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
}

type Game struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	BoxArt string `json:"box_art_url"`
}

type GamesResponse struct {
	Data []Game `json:"data"`
}

type Stream struct {
	ViewerCount int    `json:"viewer_count"`
	GameID      string `json:"game_id"`
	GameName    string `json:"game_name"`
	Language    string `json:"language"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	StartedAt   string `json:"started_at"`
	UserName    string `json:"user_name"`
}

type StreamsResponse struct {
	Data []Stream `json:"data"`
}

type GameResult struct {
	ID 		     string
	Name         string
	Category     string
	Categories   []string
	Viewers      int
	Streamers    int
	Score        float64
	Thumbnail    string
	MainLanguage string
	IsHot        bool
	Trend        string
	Platform     string
}

type PageData struct {
	TwitchGames   []GameResult
	Best          *GameResult
	Hot           []GameResult
	HotCount      int
	Sort          string
	Order         string
	Search        string
	MaxStreamers  int
	Lang          string
	LastUpdated   string
	ConnectedUser *TwitchUser
}
