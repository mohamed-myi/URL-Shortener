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
CREATE SCHEMA IF NOT EXISTS shortener;

CREATE TABLE IF NOT EXISTS shortener.urls (
  id SERIAL PRIMARY KEY,
  short_code VARCHAR(8) UNIQUE NOT NULL,
  long_url TEXT UNIQUE NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shortener_urls_short_code ON shortener.urls (short_code);
CREATE INDEX IF NOT EXISTS idx_shortener_urls_long_url ON shortener.urls (long_url);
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

// EnsureSchema runs idempotent DDL to create the shortener schema and tables.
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
