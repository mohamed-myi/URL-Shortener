package db

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"shrinkme/analytics/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a query matches no analytics records.
var ErrNotFound = errors.New("analytics record not found")

// AnalyticsRepository defines the data access contract for click analytics.
type AnalyticsRepository interface {
	RecordClick(ctx context.Context, event models.ClickEvent, geo models.GeoData) error
	GetSummary(ctx context.Context, period string) ([]models.SummaryItem, error)
	GetDetail(ctx context.Context, shortCode string) (models.DetailResponse, error)
	CleanupClicksOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
}

// PostgresAnalyticsRepository implements AnalyticsRepository against a PostgreSQL pool.
type PostgresAnalyticsRepository struct {
	pool          *pgxpool.Pool
	retentionDays int
}

// NewPostgresAnalyticsRepository creates a repository with the given retention window.
// Defaults to 90 days if retentionDays is zero or negative.
func NewPostgresAnalyticsRepository(pool *pgxpool.Pool, retentionDays int) *PostgresAnalyticsRepository {
	if retentionDays <= 0 {
		retentionDays = 90
	}
	return &PostgresAnalyticsRepository{pool: pool, retentionDays: retentionDays}
}

func (r *PostgresAnalyticsRepository) cutoffUTC() time.Time {
	return time.Now().UTC().AddDate(0, 0, -r.retentionDays)
}

// RecordClick inserts a raw click event and updates the aggregates table
// in a single transaction. Duplicate event IDs are silently ignored.
func (r *PostgresAnalyticsRepository) RecordClick(ctx context.Context, event models.ClickEvent, geo models.GeoData) error {
	if strings.TrimSpace(event.EventID) == "" {
		return errors.New("event_id is required")
	}

	referrer := strings.TrimSpace(event.Referrer)
	if referrer == "" {
		referrer = "direct"
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO analytics.clicks (event_id, short_code, timestamp, ip, referrer, country_code, region, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (event_id) DO NOTHING
	`, event.EventID, event.ShortCode, event.Timestamp, event.IP, referrer, geo.CountryCode, geo.Region, geo.City)
	if err != nil {
		return err
	}

	// Only update aggregates if a new row was actually inserted (not a duplicate).
	if tag.RowsAffected() > 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO analytics.aggregates (short_code, total_clicks, last_update, referrer_counts)
			VALUES ($1, 1, $2, jsonb_build_object($3, 1))
			ON CONFLICT (short_code) DO UPDATE SET
				total_clicks = analytics.aggregates.total_clicks + 1,
				last_update = EXCLUDED.last_update,
				referrer_counts = CASE
					WHEN analytics.aggregates.referrer_counts ? $3
					THEN jsonb_set(
						analytics.aggregates.referrer_counts,
						ARRAY[$3],
						to_jsonb((analytics.aggregates.referrer_counts->>$3)::int + 1)
					)
					ELSE analytics.aggregates.referrer_counts || jsonb_build_object($3, 1)
				END
		`, event.ShortCode, event.Timestamp, referrer)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresAnalyticsRepository) cutoffForPeriod(period string) time.Time {
	now := time.Now().UTC()
	switch period {
	case "24h":
		return now.Add(-24 * time.Hour)
	case "7d":
		return now.AddDate(0, 0, -7)
	default:
		return r.cutoffUTC()
	}
}

// GetSummary returns aggregated click counts and referrer distributions for all
// tracked short codes within the specified time period.
func (r *PostgresAnalyticsRepository) GetSummary(ctx context.Context, period string) ([]models.SummaryItem, error) {
	cutoff := r.cutoffForPeriod(period)

	query := `
		WITH filtered AS (
			SELECT
				short_code,
				timestamp,
				COALESCE(NULLIF(referrer, ''), 'direct') AS referrer
			FROM analytics.clicks
			WHERE timestamp >= $1
		),
		totals AS (
			SELECT
				short_code,
				COUNT(*)::int AS total_clicks,
				MAX(timestamp) AS last_update
			FROM filtered
			GROUP BY short_code
		),
		ref_counts AS (
			SELECT
				short_code,
				jsonb_object_agg(referrer, cnt) AS referrer_counts
			FROM (
				SELECT
					short_code,
					referrer,
					COUNT(*)::int AS cnt
				FROM filtered
				GROUP BY short_code, referrer
			) grouped
			GROUP BY short_code
		)
		SELECT
			t.short_code,
			t.total_clicks,
			t.last_update,
			COALESCE(rf.referrer_counts, '{}'::jsonb) AS referrer_counts
		FROM totals t
		LEFT JOIN ref_counts rf ON rf.short_code = t.short_code
		ORDER BY t.total_clicks DESC, t.short_code ASC
	`

	rows, err := r.pool.Query(ctx, query, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.SummaryItem, 0)
	for rows.Next() {
		var item models.SummaryItem
		var rawReferrers []byte
		if err := rows.Scan(&item.ShortCode, &item.TotalClicks, &item.LastUpdate, &rawReferrers); err != nil {
			return nil, err
		}
		item.ReferrerCounts = make(map[string]int)
		if len(rawReferrers) > 0 {
			if err := json.Unmarshal(rawReferrers, &item.ReferrerCounts); err != nil {
				return nil, err
			}
		}
		items = append(items, item)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return items, nil
}

// GetDetail returns hourly time-series, geographic, and referrer distributions
// for a single short code within the retention window.
func (r *PostgresAnalyticsRepository) GetDetail(ctx context.Context, shortCode string) (models.DetailResponse, error) {
	cutoff := r.cutoffUTC()

	response := models.DetailResponse{
		ShortCode:            shortCode,
		ClicksPerHour:        make([]models.TimeSeriesPoint, 0),
		GeoDistribution:      make([]models.DistributionItem, 0),
		ReferrerDistribution: make([]models.DistributionItem, 0),
	}

	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM analytics.clicks
		WHERE short_code = $1 AND timestamp >= $2
	`, shortCode, cutoff).Scan(&response.TotalClicks)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.DetailResponse{}, ErrNotFound
		}
		return models.DetailResponse{}, err
	}
	if response.TotalClicks == 0 {
		return models.DetailResponse{}, ErrNotFound
	}

	timeRows, err := r.pool.Query(ctx, `
		SELECT date_trunc('hour', timestamp) AS hour_bucket, COUNT(*)::int
		FROM analytics.clicks
		WHERE short_code = $1 AND timestamp >= $2
		GROUP BY hour_bucket
		ORDER BY hour_bucket ASC
	`, shortCode, cutoff)
	if err != nil {
		return models.DetailResponse{}, err
	}
	for timeRows.Next() {
		var point models.TimeSeriesPoint
		if err := timeRows.Scan(&point.Hour, &point.Clicks); err != nil {
			timeRows.Close()
			return models.DetailResponse{}, err
		}
		response.ClicksPerHour = append(response.ClicksPerHour, point)
	}
	timeRows.Close()
	if timeRows.Err() != nil {
		return models.DetailResponse{}, timeRows.Err()
	}

	geoRows, err := r.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(country_code, ''), 'UNK') AS country, COUNT(*)::int
		FROM analytics.clicks
		WHERE short_code = $1 AND timestamp >= $2
		GROUP BY country
		ORDER BY COUNT(*) DESC, country ASC
	`, shortCode, cutoff)
	if err != nil {
		return models.DetailResponse{}, err
	}
	for geoRows.Next() {
		var item models.DistributionItem
		if err := geoRows.Scan(&item.Key, &item.Count); err != nil {
			geoRows.Close()
			return models.DetailResponse{}, err
		}
		response.GeoDistribution = append(response.GeoDistribution, item)
	}
	geoRows.Close()
	if geoRows.Err() != nil {
		return models.DetailResponse{}, geoRows.Err()
	}

	refRows, err := r.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(referrer, ''), 'direct') AS source, COUNT(*)::int
		FROM analytics.clicks
		WHERE short_code = $1 AND timestamp >= $2
		GROUP BY source
		ORDER BY COUNT(*) DESC, source ASC
	`, shortCode, cutoff)
	if err != nil {
		return models.DetailResponse{}, err
	}
	for refRows.Next() {
		var item models.DistributionItem
		if err := refRows.Scan(&item.Key, &item.Count); err != nil {
			refRows.Close()
			return models.DetailResponse{}, err
		}
		response.ReferrerDistribution = append(response.ReferrerDistribution, item)
	}
	refRows.Close()
	if refRows.Err() != nil {
		return models.DetailResponse{}, refRows.Err()
	}

	return response, nil
}

// CleanupClicksOlderThan deletes raw click rows with timestamps before cutoff
// and returns the number of rows removed.
func (r *PostgresAnalyticsRepository) CleanupClicksOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM analytics.clicks
		WHERE timestamp < $1
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
