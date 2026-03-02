package service

import (
	"context"

	"shrinkme/analytics/internal/models"
)

// Repository defines the read operations required by the analytics service.
type Repository interface {
	GetSummary(ctx context.Context, period string) ([]models.SummaryItem, error)
	GetDetail(ctx context.Context, shortCode string) (models.DetailResponse, error)
}

// AnalyticsService is a thin query-side layer that delegates to the repository.
type AnalyticsService struct {
	repo Repository
}

// NewAnalyticsService creates a service backed by the given repository.
func NewAnalyticsService(repo Repository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

// Summary returns aggregated click data for all tracked short codes,
// optionally filtered by time period.
func (s *AnalyticsService) Summary(ctx context.Context, period string) ([]models.SummaryItem, error) {
	return s.repo.GetSummary(ctx, period)
}

// Detail returns per-short-code analytics including time series, geo,
// and referrer distributions.
func (s *AnalyticsService) Detail(ctx context.Context, shortCode string) (models.DetailResponse, error) {
	return s.repo.GetDetail(ctx, shortCode)
}
