package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"

	chi "github.com/go-chi/chi/v5"

	"go-video-player-starter/internal/config"
	"go-video-player-starter/internal/models"
)

// SeriesHandler serves series pages
type SeriesHandler struct {
	tmpl *template.Template
	cfg  *config.Config
	db   *sql.DB // optional: for later DB wiring
}

func NewSeriesHandler(t *template.Template, cfg *config.Config) *SeriesHandler {
	return &SeriesHandler{tmpl: t, cfg: cfg}
}

// EpisodePage renders the page for a given episode
func (s *SeriesHandler) EpisodePage(w http.ResponseWriter, r *http.Request) {
	seriesID := chi.URLParam(r, "seriesID")
	numStr := chi.URLParam(r, "number")
	num, err := strconv.Atoi(numStr)
	if err != nil || num < 1 {
		num = 1
	}

	var series models.Series
	if s.cfg.UseMock {
		series = models.MockSeries(seriesID)
	} else {
		// TODO: implement DB retrieval via models package
		series = models.MockSeries(seriesID)
	}

	// Choose the current episode by number (fallback to first)
	current := models.FindEpisodeByNumber(series.Episodes, num)
	if current == nil && len(series.Episodes) > 0 {
		current = &series.Episodes[0]
	}

	// prepare a view model
	view := struct {
		Series  models.Series
		Current *models.Episode
	}{
		Series:  series,
		Current: current,
	}

	if err := s.tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
		log.Printf("template error: %v", err)
	}
}

// SeriesJSON returns JSON metadata for a series
func (s *SeriesHandler) SeriesJSON(w http.ResponseWriter, r *http.Request) {
	seriesID := chi.URLParam(r, "seriesID")
	series := models.MockSeries(seriesID)

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(series.ToJSON()))
}
