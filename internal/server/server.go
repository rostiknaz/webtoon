package server

import (
	"html/template"
	"net/http"
	"path/filepath"

	chi "github.com/go-chi/chi/v5"

	"go-video-player-starter/internal/config"
	"go-video-player-starter/internal/handlers"
)

func New(cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	// Parse templates
	tmpl := template.Must(template.ParseFiles(
		filepath.Join("internal", "templates", "layout.html"),
		filepath.Join("internal", "templates", "episode.html"),
	))

	// Static files (if you need local assets)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Handlers
	svc := handlers.NewSeriesHandler(tmpl, cfg)

	r.Get("/series/{seriesID}/episode/{number}", svc.EpisodePage)
	// Optional: API endpoint to fetch JSON metadata
	r.Get("/api/series/{seriesID}", svc.SeriesJSON)

	return r
}
