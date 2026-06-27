# StreamScout
![banner.png](img/banner.png)

A lightweight Go web application + browser extension that shows the best games to stream on **Twitch** based on viewer-to-streamer ratio and opportunity score.

The goal is to help new or growing streamers find **low-competition, high-visibility categories**.

---

## Features

* Fetches live categories from the **Twitch API**
* Calculates an **opportunity score** per game
* Detects **low competition ("Hot") games**
* Best game suggestion
* Language filtering & search
* Sorting (name, viewers, streamers, score)
* Server-side auto-refresh every 5 minutes
* **Browser extension** — Top 3 games with thumbnails, score, and live updates via SSE
* Game categories fetched from **IGDB** (Twitch's game database)
* **Connect with Twitch** — OAuth login to view your channel info
* Streamer dashboard: followers, total views, live status
* Graceful shutdown on SIGINT/SIGTERM

---

## Tech Stack

* **Go (Golang)**
* Standard library (`net/http`, `html/template`)
* Twitch Helix API + IGDB API
* **Browser Extension** — Chrome Manifest V3
* **Server-Sent Events** — Real-time push to extension

---

## Project Structure

```
project/
│
├── main.go              — Entry point, routes
├── go.mod / go.sum
├── Dockerfile
├── docker-compose.yml
├── .env / .env.example
├── categories.json      — Game categories lookup (fallback)
├── history.json          — Viewer count history for trends
│
├── assets/
│   └── StreamScout.svg   — Logo (used in extension icons)
│
├── extension/            — Chrome browser extension
│   ├── manifest.json
│   ├── popup.html        — Top 3 popup UI
│   ├── popup.js          — Fetch + SSE refresh
│   ├── styles.css
│   └── icons/            — icon16/48/128 (StreamScout logo)
│
├── handlers/
│   ├── index.go          — Dashboard handler
│   ├── api.go            — /api/top-games JSON + SSE stream
│   └── twitch_auth.go    — Twitch OAuth login/callback + sessions
│
├── models/
│   ├── game.go           — Game, Stream, GameResult, PageData
│   └── twitch_user.go    — TwitchUser model
│
├── services/
│   ├── twitch.go         — Twitch API client, data fetching, scoring
│   ├── twitch_auth.go    — OAuth token exchange, user/stream API
│   ├── categories.go     — Game category lookup (local + IGDB)
│   ├── rawg.go           — IGDB genre fetcher
│   └── broadcaster.go    — SSE pub/sub for live updates
│
├── templates/
│   └── index.html        — Dashboard
│
├── utils/
│   └── history.go        — Load/save history helpers
│
└── img/
    └── banner.png
```

---

## Requirements

* Go **1.25+**
* Twitch Developer credentials

---

## Environment Variables

| Variable | Description |
|----------|-------------|
| `TWITCH_CLIENT_ID` | Twitch app client ID |
| `TWITCH_CLIENT_SECRET` | Twitch app client secret |
| `TWITCH_REDIRECT_URL` | OAuth callback URL (e.g. `http://localhost:8080/auth/twitch/callback`) |

Set them in `.env` (shared):

```
TWITCH_CLIENT_ID=your_client_id
TWITCH_CLIENT_SECRET=your_client_secret
TWITCH_REDIRECT_URL=http://localhost:8080/auth/twitch/callback
```

---

## Installation

1. Clone the repository:

```bash
git clone https://github.com/your-username/stream-scout.git
cd stream-scout
```

2. Install dependencies:

```bash
go mod tidy
```

3. Create a `.env` file with your Twitch credentials.

4. Run the server:

```bash
go run main.go
```

---

## Usage

```
http://localhost:8080
```

### Connect with Twitch

Click **"Connect with Twitch"** in the top-right corner to log in with your Twitch account. Once connected, your channel info (display name, avatar, followers, total views, and live status) appears on the dashboard.

### Dashboard

- **Banner cards**: Viewer-to-Streamer Ratio, Top Opportunity Score, Low Competition count
- **Filters**: Search by game name, filter by language, max streamers
- **Table**: Ranked game list with thumbnail, name, category tags, ratio bar, score badge, viewers, and streamers
- **Hot rows**: Low-competition games highlighted in green

---

## Browser Extension

The Chrome extension shows the **Top 3 games by opportunity score** directly from your toolbar.

### Features

- Displays game thumbnail, name, opportunity score, viewers, and streamers
- Uses the StreamScout logo as the extension icon
- **Live updates** via SSE — refreshes automatically when the server fetches new data
- Links to the full dashboard

### Install (dev mode)

1. Open `chrome://extensions`
2. Enable **Developer mode**
3. Click **Load unpacked** and select the `extension/` folder
4. The **StreamScout** extension will appear in your toolbar

---

## Opportunity Score

```
Score = Viewers / Streamers
```

Higher score = better chance to get discovered.

### Score Guide

| Score | Meaning               | Color  |
| ----- | --------------------- | ------ |
| 80+   | Excellent opportunity | 🟢 Green |
| 40–79 | Moderate opportunity  | 🟡 Yellow |
| <40   | High competition      | 🔴 Red |

---

## Game Categories

Categories (genres) are fetched from **IGDB** (the official Twitch game database) using your Twitch app credentials. No additional API key required.

A local `categories.json` file serves as a fallback cache for common games.

---

## Auto Refresh

The server fetches fresh data from the Twitch API every **5 minutes** via a background goroutine. The dashboard page also performs a client-side refresh to match.

The **extension** receives live updates via a **Server-Sent Events** endpoint (`/api/top-games/stream`) that pushes a `refresh` event whenever new data is available. On shutdown (Ctrl+C or SIGTERM), the server exits cleanly, stopping the refresh loop.

---

## Future Improvements

* Historical trend charts
* Alerts for hot categories (email, Discord)
* Kick.com integration
* Multi-platform comparison
* Export / share opportunity lists
* User registration & login with PostgreSQL (db/auth code exists but disabled)

---

## License

MIT License.

---

## Author

Built for streamers looking to grow faster on Twitch.
