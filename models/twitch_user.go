package models

type TwitchUser struct {
	ID              string
	Login           string
	DisplayName     string
	ProfileImageURL string
	ViewCount       int
	Followers       int
	IsLive          bool
	StreamTitle     string
	StreamGameName  string
	StreamViewers   int
}

type TwitchUserAPI struct {
	ID              string `json:"id"`
	Login           string `json:"login"`
	DisplayName     string `json:"display_name"`
	ProfileImageURL string `json:"profile_image_url"`
	ViewCount       int    `json:"view_count"`
}
