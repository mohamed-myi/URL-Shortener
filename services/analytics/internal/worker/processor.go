package worker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"shrinkme/analytics/internal/models"

	"github.com/rs/zerolog"
)

// GeoResolver maps an IP address to geographic metadata.
type GeoResolver interface {
	Resolve(ctx context.Context, ipAddress string) (models.GeoData, error)
}

// Repository persists processed click events.
type Repository interface {
	RecordClick(ctx context.Context, event models.ClickEvent, geo models.GeoData) error
}

// CleanupRepository provides retention-based deletion of old click rows.
type CleanupRepository interface {
	CleanupClicksOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
}

// EventProcessor deserializes stream payloads, enriches them with geo data,
// and persists the result. It implements the consumer.Processor interface.
type EventProcessor struct {
	repo   Repository
	geo    GeoResolver
	logger zerolog.Logger
}

// NewEventProcessor creates a processor that writes to repo and resolves
// geography via geo.
func NewEventProcessor(repo Repository, geo GeoResolver, logger zerolog.Logger) *EventProcessor {
	return &EventProcessor{repo: repo, geo: geo, logger: logger}
}

// Process unmarshals a click event JSON payload, derives an idempotency key
// if missing, resolves geolocation, and records the click.
func (p *EventProcessor) Process(ctx context.Context, payload []byte) error {
	var event models.ClickEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	event.ShortCode = strings.TrimSpace(event.ShortCode)
	if event.ShortCode == "" {
		return errors.New("event short_code is required")
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	event.EventID = strings.TrimSpace(event.EventID)
	if event.EventID == "" {
		hash := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s", event.ShortCode, event.Timestamp.UTC().Format(time.RFC3339Nano), event.IP, event.Referrer)))
		event.EventID = hex.EncodeToString(hash[:])
	}

	event.Referrer = strings.TrimSpace(event.Referrer)
	if event.Referrer == "" {
		event.Referrer = "direct"
	}

	geoData, err := p.geo.Resolve(ctx, event.IP)
	if err != nil {
		p.logger.Warn().Err(err).Str("ip", event.IP).Msg("geo resolution failed; using fallback")
		geoData = models.GeoData{CountryCode: "UNK"}
	}

	if err := p.repo.RecordClick(ctx, event, geoData); err != nil {
		return err
	}

	p.logger.Debug().Str("short_code", event.ShortCode).Msg("click event recorded")
	return nil
}

// StartCleanupLoop runs a periodic deletion of click events older than
// retentionDays. It blocks until ctx is cancelled.
func StartCleanupLoop(ctx context.Context, repo CleanupRepository, interval time.Duration, retentionDays int, logger zerolog.Logger) {
	if retentionDays <= 0 {
		retentionDays = 90
	}
	if interval <= 0 {
		interval = time.Hour
	}

	runCleanup := func() {
		cutoff := time.Now().UTC().AddDate(0, 0, -retentionDays)
		deleted, err := repo.CleanupClicksOlderThan(ctx, cutoff)
		if err != nil {
			logger.Error().Err(err).Msg("failed to cleanup expired click events")
			return
		}
		logger.Info().Int64("deleted_rows", deleted).Msg("click retention cleanup complete")
	}

	runCleanup()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCleanup()
		}
	}
}
