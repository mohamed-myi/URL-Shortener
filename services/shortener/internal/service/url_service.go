package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"shrinkme/shortener/internal/db"
	"shrinkme/shortener/internal/models"
	"shrinkme/shortener/internal/utils"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrInvalidURL signals that the provided URL failed validation.
var ErrInvalidURL = errors.New("invalid long_url")

// ErrURLNotFound signals that no URL record exists for the given short code.
var ErrURLNotFound = errors.New("short code not found")

// ErrCodeExhaust signals that a unique short code could not be generated
// after the maximum number of attempts.
var ErrCodeExhaust = errors.New("unable to allocate unique short code")

const codeLength = 8

// URLService implements shortening and resolution logic against the URL repository.
type URLService struct {
	repo    db.URLRepository
	baseURL string
}

// NewURLService creates a URLService that builds short URLs relative to baseURL.
func NewURLService(repo db.URLRepository, baseURL string) *URLService {
	return &URLService{repo: repo, baseURL: baseURL}
}

// Shorten validates the URL, deduplicates against existing entries, and persists
// a new short code if needed. Up to 20 code generation attempts handle collisions.
func (s *URLService) Shorten(ctx context.Context, longURL string) (models.ShortenResponse, error) {
	normalized, err := utils.ValidateAndNormalizeURL(longURL)
	if err != nil {
		return models.ShortenResponse{}, ErrInvalidURL
	}

	existing, err := s.repo.GetByLongURL(ctx, normalized)
	if err == nil {
		return s.toResponse(existing), nil
	}
	if !errors.Is(err, db.ErrNotFound) {
		return models.ShortenResponse{}, err
	}

	for attempt := 0; attempt < 20; attempt++ {
		shortCode, genErr := utils.GenerateBase62(codeLength)
		if genErr != nil {
			return models.ShortenResponse{}, genErr
		}

		exists, existsErr := s.repo.ExistsShortCode(ctx, shortCode)
		if existsErr != nil {
			return models.ShortenResponse{}, existsErr
		}
		if exists {
			continue
		}

		created, createErr := s.repo.Create(ctx, shortCode, normalized)
		if createErr != nil {
			var pgErr *pgconn.PgError
			if errors.As(createErr, &pgErr) && pgErr.Code == "23505" {
				// Concurrent create may have inserted the same long URL already.
				existing, getErr := s.repo.GetByLongURL(ctx, normalized)
				if getErr == nil {
					return s.toResponse(existing), nil
				}
				continue
			}
			return models.ShortenResponse{}, createErr
		}

		return s.toResponse(created), nil
	}

	return models.ShortenResponse{}, ErrCodeExhaust
}

// Resolve looks up the original URL for a short code. Returns ErrURLNotFound
// when the code does not exist.
func (s *URLService) Resolve(ctx context.Context, shortCode string) (*models.URL, error) {
	urlRecord, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}
	return urlRecord, nil
}

func (s *URLService) toResponse(record *models.URL) models.ShortenResponse {
	return models.ShortenResponse{
		ShortURL:  fmt.Sprintf("%s/%s", s.baseURL, record.ShortCode),
		ID:        strconv.FormatInt(record.ID, 10),
		ShortCode: record.ShortCode,
	}
}
