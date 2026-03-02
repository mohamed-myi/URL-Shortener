package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"shrinkme/analytics/internal/db"
	"shrinkme/analytics/internal/models"

	"github.com/rs/zerolog"
)

type mockService struct {
	summaryItems []models.SummaryItem
	detail       models.DetailResponse
	detailErr    error
}

func (m *mockService) Summary(_ context.Context, _ string) ([]models.SummaryItem, error) {
	return m.summaryItems, nil
}

func (m *mockService) Detail(_ context.Context, _ string) (models.DetailResponse, error) {
	if m.detailErr != nil {
		return models.DetailResponse{}, m.detailErr
	}
	return m.detail, nil
}

func TestSummaryHandler(t *testing.T) {
	svc := &mockService{summaryItems: []models.SummaryItem{{ShortCode: "abc12345", TotalClicks: 10, LastUpdate: time.Now()}}}
	h := NewHandler(svc, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/summary", nil)
	res := httptest.NewRecorder()
	h.Router().ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
}

func TestDetailNotFound(t *testing.T) {
	svc := &mockService{detailErr: db.ErrNotFound}
	h := NewHandler(svc, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/abc12345", nil)
	res := httptest.NewRecorder()
	h.Router().ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", res.Code)
	}
}

func TestDetailUnexpectedError(t *testing.T) {
	svc := &mockService{detailErr: errors.New("boom")}
	h := NewHandler(svc, zerolog.Nop())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/abc12345", nil)
	res := httptest.NewRecorder()
	h.Router().ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", res.Code)
	}
}
