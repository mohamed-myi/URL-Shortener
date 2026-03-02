package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shrinkme/shortener/internal/models"
	"shrinkme/shortener/internal/service"

	"github.com/rs/zerolog"
)

type mockURLService struct {
	shortenResp models.ShortenResponse
	shortenErr  error
	resolveURL  *models.URL
	resolveErr  error
}

func (m *mockURLService) Shorten(_ context.Context, _ string) (models.ShortenResponse, error) {
	if m.shortenErr != nil {
		return models.ShortenResponse{}, m.shortenErr
	}
	return m.shortenResp, nil
}

func (m *mockURLService) Resolve(_ context.Context, _ string) (*models.URL, error) {
	if m.resolveErr != nil {
		return nil, m.resolveErr
	}
	return m.resolveURL, nil
}

type mockPublisher struct{}

func (m *mockPublisher) PublishClickEvent(_ context.Context, _ models.ClickEvent) error {
	return nil
}

func noopRateLimit(next http.Handler) http.Handler { return next }

func TestHealthEndpoint(t *testing.T) {
	svc := &mockURLService{}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
}

func TestShortenSuccess(t *testing.T) {
	svc := &mockURLService{
		shortenResp: models.ShortenResponse{
			ShortURL:  "http://localhost:8080/abcd1234",
			ID:        "1",
			ShortCode: "abcd1234",
		},
	}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	body := `{"long_url": "https://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}

	var resp models.ShortenResponse
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ShortCode != "abcd1234" {
		t.Fatalf("expected short_code abcd1234, got %s", resp.ShortCode)
	}
}

func TestShortenInvalidBody(t *testing.T) {
	svc := &mockURLService{}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	svc := &mockURLService{shortenErr: service.ErrInvalidURL}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	body := `{"long_url": "not-a-url"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}
}

func TestRedirectFound(t *testing.T) {
	svc := &mockURLService{
		resolveURL: &models.URL{
			ID:        1,
			ShortCode: "abcd1234",
			LongURL:   "https://example.com",
			CreatedAt: time.Now(),
		},
	}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/abcd1234", nil)
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", res.Code)
	}
	loc := res.Header().Get("Location")
	if loc != "https://example.com" {
		t.Fatalf("expected redirect to https://example.com, got %s", loc)
	}
}

func TestRedirectNotFound(t *testing.T) {
	svc := &mockURLService{resolveErr: service.ErrURLNotFound}
	h := NewHandler(svc, &mockPublisher{}, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/abcd1234", nil)
	res := httptest.NewRecorder()
	h.Router(noopRateLimit).ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", res.Code)
	}
}
