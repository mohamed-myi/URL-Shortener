package db

import (
	"context"
	"errors"

	"shrinkme/shortener/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a query matches no rows.
var ErrNotFound = errors.New("record not found")

// URLRepository defines the data access contract for shortened URLs.
type URLRepository interface {
	GetByLongURL(ctx context.Context, longURL string) (*models.URL, error)
	GetByShortCode(ctx context.Context, shortCode string) (*models.URL, error)
	Create(ctx context.Context, shortCode, longURL string) (*models.URL, error)
	ExistsShortCode(ctx context.Context, shortCode string) (bool, error)
}

// PostgresURLRepository implements URLRepository against a PostgreSQL pool.
type PostgresURLRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresURLRepository wraps an existing connection pool.
func NewPostgresURLRepository(pool *pgxpool.Pool) *PostgresURLRepository {
	return &PostgresURLRepository{pool: pool}
}

func (r *PostgresURLRepository) GetByLongURL(ctx context.Context, longURL string) (*models.URL, error) {
	const query = `
		SELECT id, short_code, long_url, created_at
		FROM shortener.urls
		WHERE long_url = $1
	`
	return r.getOne(ctx, query, longURL)
}

func (r *PostgresURLRepository) GetByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	const query = `
		SELECT id, short_code, long_url, created_at
		FROM shortener.urls
		WHERE short_code = $1
	`
	return r.getOne(ctx, query, shortCode)
}

func (r *PostgresURLRepository) Create(ctx context.Context, shortCode, longURL string) (*models.URL, error) {
	const query = `
		INSERT INTO shortener.urls (short_code, long_url)
		VALUES ($1, $2)
		RETURNING id, short_code, long_url, created_at
	`

	row := r.pool.QueryRow(ctx, query, shortCode, longURL)
	var record models.URL
	if err := row.Scan(&record.ID, &record.ShortCode, &record.LongURL, &record.CreatedAt); err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *PostgresURLRepository) ExistsShortCode(ctx context.Context, shortCode string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM shortener.urls WHERE short_code = $1)`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, shortCode).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PostgresURLRepository) getOne(ctx context.Context, query, value string) (*models.URL, error) {
	row := r.pool.QueryRow(ctx, query, value)
	var record models.URL
	if err := row.Scan(&record.ID, &record.ShortCode, &record.LongURL, &record.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &record, nil
}
