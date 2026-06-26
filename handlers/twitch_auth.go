package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"

	"stream-scout/models"
	"stream-scout/services"
)

type session struct {
	User         models.TwitchUser
	AccessToken  string
	RefreshToken string
}

var (
	sessionStore = make(map[string]*session)
	sessionMu    sync.RWMutex
)

func generateSessionID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func getSession(r *http.Request) *models.TwitchUser {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}
	sessionMu.RLock()
	s, ok := sessionStore[cookie.Value]
	sessionMu.RUnlock()
	if !ok {
		return nil
	}
	return &s.User
}

func TwitchLoginHandler(w http.ResponseWriter, r *http.Request) {
	url := services.GetTwitchOAuthURL()
	http.Redirect(w, r, url, http.StatusSeeOther)
}

func TwitchCallbackHandler(w http.ResponseWriter, r *http.Request) {
	errParam := r.URL.Query().Get("error")
	if errParam != "" {
		log.Printf("Twitch auth denied: %s", errParam)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	accessToken, refreshToken, err := services.ExchangeCodeForToken(code)
	if err != nil {
		log.Printf("Token exchange error: %v", err)
		http.Error(w, "Authentication failed", http.StatusInternalServerError)
		return
	}

	user, err := services.FetchTwitchUser(accessToken)
	if err != nil {
		log.Printf("Fetch user error: %v", err)
		http.Error(w, "Failed to fetch user info", http.StatusInternalServerError)
		return
	}

	followers, err := services.FetchFollowerCount(accessToken, user.ID)
	if err != nil {
		log.Printf("Fetch followers error: %v", err)
	} else {
		user.Followers = followers
	}

	stream := services.FetchUserStream(accessToken, user.ID)
	if stream != nil && stream.Type == "live" {
		user.IsLive = true
		user.StreamTitle = stream.Title
		user.StreamGameName = stream.GameName
		user.StreamViewers = stream.ViewerCount
	}

	sessionID := generateSessionID()
	sessionMu.Lock()
	sessionStore[sessionID] = &session{
		User:         *user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
	sessionMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		sessionMu.Lock()
		delete(sessionStore, cookie.Value)
		sessionMu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
