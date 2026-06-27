package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"stream-scout/handlers"
	"stream-scout/services"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Failed to load .env: %v", err)
	}

	services.LoadCategories("categories.json")

	// Static files
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))

	// Routes
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/api/top-games", handlers.TopGamesHandler)
	http.HandleFunc("/api/top-games/stream", handlers.TopGamesStreamHandler)
	http.HandleFunc("/auth/twitch/login", handlers.TwitchLoginHandler)
	http.HandleFunc("/auth/twitch/callback", handlers.TwitchCallbackHandler)
	http.HandleFunc("/auth/logout", handlers.LogoutHandler)

	// Fetch data on startup so the page isn't empty on first load
	services.FetchData()

	// Start periodic data refresh (every 5 minutes)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go services.StartDataRefresh(ctx, 5*time.Minute)

	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Printf("Server stopped: %v", err)
	}
}
