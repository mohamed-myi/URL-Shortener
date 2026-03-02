package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

const maxRetries = 5

const bootstrapSQL = `
CREATE SCHEMA IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.clicks (
  id SERIAL PRIMARY KEY,
  event_id VARCHAR(64) NOT NULL UNIQUE,
  short_code VARCHAR(8) NOT NULL,
  timestamp TIMESTAMPTZ NOT NULL,
  ip VARCHAR(40) NOT NULL,
  referrer TEXT,
  country_code VARCHAR(3),
  region TEXT,
  city TEXT
);

CREATE TABLE IF NOT EXISTS analytics.aggregates (
  short_code VARCHAR(8) PRIMARY KEY,
  total_clicks INT NOT NULL DEFAULT 0,
  last_update TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  referrer_counts JSONB NOT NULL DEFAULT '{}'::jsonb
);

ALTER TABLE analytics.clicks ADD COLUMN IF NOT EXISTS event_id VARCHAR(64);
UPDATE analytics.clicks
SET event_id = md5(id::text || '-' || short_code || '-' || extract(epoch from timestamp)::text || '-' || COALESCE(ip, ''))
WHERE event_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_analytics_clicks_timestamp ON analytics.clicks (timestamp);
CREATE INDEX IF NOT EXISTS idx_analytics_clicks_short_code_timestamp ON analytics.clicks (short_code, timestamp DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_analytics_clicks_event_id ON analytics.clicks (event_id);
CREATE INDEX IF NOT EXISTS idx_analytics_aggregates_short_code ON analytics.aggregates (short_code);
CREATE INDEX IF NOT EXISTS idx_analytics_aggregates_short_code_last_update ON analytics.aggregates (short_code, last_update);
`

// ConnectWithRetry opens a PostgreSQL connection pool with exponential backoff,
// retrying up to 5 times before giving up.
func ConnectWithRetry(ctx context.Context, databaseURL string, maxConns int32, logger zerolog.Logger) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = maxConns

	var pool *pgxpool.Pool
	for attempt := 1; attempt <= maxRetries; attempt++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			pingErr := pool.Ping(ctx)
			if pingErr == nil {
				return pool, nil
			}
			err = pingErr
			pool.Close()
		}

		logger.Warn().Err(err).Int("attempt", attempt).Msg("postgres connection attempt failed")
		if attempt == maxRetries {
			break
		}

		backoff := time.Duration(1<<uint(attempt-1)) * 200 * time.Millisecond
		if waitErr := waitWithContext(ctx, backoff); waitErr != nil {
			return nil, waitErr
		}
	}

	return nil, errors.New("unable to connect to postgres after retries")
}

// EnsureSchema runs idempotent DDL to create the analytics schema, tables, and indexes.
func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, bootstrapSQL)
	return err
}

func waitWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
