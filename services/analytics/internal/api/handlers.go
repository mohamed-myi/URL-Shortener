package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"shrinkme/analytics/internal/db"
	"shrinkme/analytics/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
)

// AnalyticsService defines the query operations the handler delegates to.
type AnalyticsService interface {
	Summary(ctx context.Context, period string) ([]models.SummaryItem, error)
	Detail(ctx context.Context, shortCode string) (models.DetailResponse, error)
}

// Handler wires HTTP routes to the analytics service.
type Handler struct {
	service AnalyticsService
	logger  zerolog.Logger
}

// NewHandler returns a Handler backed by the given service and logger.
func NewHandler(service AnalyticsService, logger zerolog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// Router builds the Chi router with CORS and all analytics routes.
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", h.health)
	r.Get("/api/v1/analytics/summary", h.summary)
	r.Get("/api/v1/analytics/{short_code}", h.detail)

	return r
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	items, err := h.service.Summary(r.Context(), period)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to load summary analytics")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to load summary"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "short_code")
	payload, err := h.service.Detail(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "short code analytics not found"})
			return
		}
		h.logger.Error().Err(err).Str("short_code", shortCode).Msg("failed to load detail analytics")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to load detail"})
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
