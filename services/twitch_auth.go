package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"stream-scout/models"
)

func twitchRedirectURL() string {
	return os.Getenv("TWITCH_REDIRECT_URL")
}

type tokenExchangeResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type twitchUsersResponse struct {
	Data []models.TwitchUserAPI `json:"data"`
}

type twitchFollowersResponse struct {
	Total int `json:"total"`
}

func GetTwitchOAuthURL() string {
	redirect := twitchRedirectURL()
	clientID := twitchClientID()
	scope := url.QueryEscape("user:read:email moderator:read:followers")
	url := fmt.Sprintf(
		"https://id.twitch.tv/oauth2/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=%s",
		clientID, redirect, scope,
	)
	log.Printf("[Twitch OAuth] client_id=%s redirect_uri=%s", clientID, redirect)
	return url
}

func ExchangeCodeForToken(code string) (accessToken, refreshToken string, err error) {
	redirect := twitchRedirectURL()
	log.Printf("[Twitch Token Exchange] redirect_uri=%s", redirect)

	form := url.Values{}
	form.Add("client_id", twitchClientID())
	form.Add("client_secret", twitchClientSecret())
	form.Add("code", code)
	form.Add("grant_type", "authorization_code")
	form.Add("redirect_uri", redirect)

	resp, err := http.PostForm("https://id.twitch.tv/oauth2/token", form)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("token exchange failed: %s", string(body))
	}

	var data tokenExchangeResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return "", "", err
	}

	return data.AccessToken, data.RefreshToken, nil
}

func FetchTwitchUser(accessToken string) (*models.TwitchUser, error) {
	req, _ := http.NewRequest("GET", "https://api.twitch.tv/helix/users", nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result twitchUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no user data returned")
	}

	apiUser := result.Data[0]
	return &models.TwitchUser{
		ID:              apiUser.ID,
		Login:           apiUser.Login,
		DisplayName:     apiUser.DisplayName,
		ProfileImageURL: apiUser.ProfileImageURL,
		ViewCount:       apiUser.ViewCount,
	}, nil
}

func FetchFollowerCount(accessToken, broadcasterID string) (int, error) {
	url := fmt.Sprintf("https://api.twitch.tv/helix/channels/followers?broadcaster_id=%s", broadcasterID)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var result twitchFollowersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Total, nil
}

func FetchUserStream(accessToken, userID string) *models.Stream {
	url := fmt.Sprintf("https://api.twitch.tv/helix/streams?user_id=%s", userID)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Client-ID", twitchClientID())
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var data StreamsResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil
	}

	if len(data.Data) == 0 {
		return nil
	}

	return &data.Data[0]
}
