package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"shrinkme/shortener/internal/middleware"
	"shrinkme/shortener/internal/models"
	"shrinkme/shortener/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// Publisher sends click events to an event stream for downstream processing.
type Publisher interface {
	PublishClickEvent(ctx context.Context, event models.ClickEvent) error
}

// URLService defines the business operations the handler delegates to.
type URLService interface {
	Shorten(ctx context.Context, longURL string) (models.ShortenResponse, error)
	Resolve(ctx context.Context, shortCode string) (*models.URL, error)
}

// Handler wires HTTP routes to the shortener service and click publisher.
type Handler struct {
	service   URLService
	publisher Publisher
	logger    zerolog.Logger
}

// NewHandler returns a Handler backed by the given service, publisher, and logger.
func NewHandler(svc URLService, publisher Publisher, logger zerolog.Logger) *Handler {
	return &Handler{service: svc, publisher: publisher, logger: logger}
}

// Router builds the Chi router with CORS, rate limiting, and all shortener routes.
func (h *Handler) Router(rateLimit func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", h.health)
	r.With(rateLimit).Post("/api/v1/shorten", h.shorten)
	r.With(rateLimit).Get("/{short_code:[A-Za-z0-9]{8}}", h.redirect)

	return r
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	var req models.ShortenRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "invalid request body"})
		return
	}

	longURL := strings.TrimSpace(req.LongURL)
	if longURL == "" {
		longURL = strings.TrimSpace(req.URL)
	}

	resp, err := h.service.Shorten(r.Context(), longURL)
	if err != nil {
		if errors.Is(err, service.ErrInvalidURL) {
			writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "invalid URL"})
			return
		}
		h.logger.Error().Err(err).Msg("failed to shorten URL")
		writeJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "unable to shorten URL"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "short_code")
	urlRecord, err := h.service.Resolve(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, service.ErrURLNotFound) {
			writeJSON(w, http.StatusNotFound, models.ErrorResponse{Error: "short code not found"})
			return
		}
		h.logger.Error().Err(err).Str("short_code", shortCode).Msg("failed to resolve short code")
		writeJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "unable to resolve short code"})
		return
	}

	event := models.ClickEvent{
		EventID:   uuid.NewString(),
		ShortCode: shortCode,
		Timestamp: time.Now().UTC(),
		Referrer:  referrerFromRequest(r),
		IP:        middleware.ExtractClientIP(r),
	}

	h.publish(event)

	http.Redirect(w, r, urlRecord.LongURL, http.StatusFound)
}

func (h *Handler) publish(event models.ClickEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.publisher.PublishClickEvent(ctx, event); err != nil {
		h.logger.Warn().Err(err).Str("short_code", event.ShortCode).Msg("failed to publish click event")
	}
}

func referrerFromRequest(r *http.Request) string {
	referrer := r.Referer()
	if referrer == "" {
		return "direct"
	}
	return referrer
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
