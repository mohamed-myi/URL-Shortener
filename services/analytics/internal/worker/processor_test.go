package worker

import (
	"context"
	"testing"
	"time"

	"shrinkme/analytics/internal/models"

	"github.com/rs/zerolog"
)

type mockRepo struct {
	recorded bool
	event    models.ClickEvent
	geo      models.GeoData
}

func (m *mockRepo) RecordClick(_ context.Context, event models.ClickEvent, geo models.GeoData) error {
	m.recorded = true
	m.event = event
	m.geo = geo
	return nil
}

type mockGeo struct{}

func (m *mockGeo) Resolve(_ context.Context, _ string) (models.GeoData, error) {
	return models.GeoData{CountryCode: "US", Region: "CA", City: "San Francisco"}, nil
}

func TestProcessEvent(t *testing.T) {
	repo := &mockRepo{}
	processor := NewEventProcessor(repo, &mockGeo{}, zerolog.Nop())

	payload := []byte(`{"short_code":"abc12345","timestamp":"2026-02-19T02:12:00Z","referrer":"","ip":"1.2.3.4"}`)
	if err := processor.Process(context.Background(), payload); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !repo.recorded {
		t.Fatal("expected event to be recorded")
	}
	if repo.event.ShortCode != "abc12345" {
		t.Fatalf("unexpected short code: %s", repo.event.ShortCode)
	}
	if repo.event.Referrer != "direct" {
		t.Fatalf("expected default referrer to be direct, got %s", repo.event.Referrer)
	}
	if repo.geo.CountryCode != "US" {
		t.Fatalf("expected geo country US, got %s", repo.geo.CountryCode)
	}
}

func TestProcessEventInvalidPayload(t *testing.T) {
	processor := NewEventProcessor(&mockRepo{}, &mockGeo{}, zerolog.Nop())
	if err := processor.Process(context.Background(), []byte("invalid")); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

func TestStartCleanupLoopDefaults(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cleanupCalls := int64(0)
	repo := cleanupRepoFunc(func(_ context.Context, _ time.Time) (int64, error) {
		cleanupCalls++
		cancel()
		return 0, nil
	})

	StartCleanupLoop(ctx, repo, 0, 0, zerolog.Nop())

	if cleanupCalls == 0 {
		t.Fatal("expected cleanup loop to run at least once")
	}
}

type cleanupRepoFunc func(ctx context.Context, cutoff time.Time) (int64, error)

func (f cleanupRepoFunc) CleanupClicksOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	return f(ctx, cutoff)
}
