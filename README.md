# go-video-player-starter


Minimal Go server that renders an episode page with XGPlayer and an episode list. Video playback is handled by the browser via HLS served from a CDN (no video bytes served by Go).


## Features
- chi router
- Server-side templates (`html/template`) for fast initial load
- XGPlayer integration (loaded from CDN)
- Mock data mode and placeholder for Postgres integration
- Clean separation of handlers, templates, and models


## How to run


1. Install Go (1.20+ recommended)
2. Clone and `cd` into the project
3. `go mod tidy`
4. Run in mock mode:


```bash
USE_MOCK=1 go run ./cmd/app
```


Open `http://localhost:8080/series/1/episode/1` in your browser.


## Environment
- `USE_MOCK` (optional): if set to `1`, server uses in-memory mock data instead of DB
- `ADDR` (optional): address to listen on (default `:8080`)


## Integrating with Postgres
See `internal/models/models.go` for a simple placeholder to plug in database/sql or a driver of your choice.