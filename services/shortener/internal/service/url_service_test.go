package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"shrinkme/shortener/internal/db"
	"shrinkme/shortener/internal/models"
)

type mockRepo struct {
	byLong map[string]*models.URL
	byCode map[string]*models.URL
	nextID int64
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		byLong: make(map[string]*models.URL),
		byCode: make(map[string]*models.URL),
		nextID: 1,
	}
}

func (m *mockRepo) GetByLongURL(_ context.Context, longURL string) (*models.URL, error) {
	if value, ok := m.byLong[longURL]; ok {
		return value, nil
	}
	return nil, db.ErrNotFound
}

func (m *mockRepo) GetByShortCode(_ context.Context, shortCode string) (*models.URL, error) {
	if value, ok := m.byCode[shortCode]; ok {
		return value, nil
	}
	return nil, db.ErrNotFound
}

func (m *mockRepo) Create(_ context.Context, shortCode, longURL string) (*models.URL, error) {
	if _, exists := m.byCode[shortCode]; exists {
		return nil, errors.New("duplicate short code")
	}

	record := &models.URL{
		ID:        m.nextID,
		ShortCode: shortCode,
		LongURL:   longURL,
		CreatedAt: time.Now(),
	}
	m.nextID++
	m.byCode[shortCode] = record
	m.byLong[longURL] = record
	return record, nil
}

func (m *mockRepo) ExistsShortCode(_ context.Context, shortCode string) (bool, error) {
	_, exists := m.byCode[shortCode]
	return exists, nil
}

func TestShortenReturnsExisting(t *testing.T) {
	repo := newMockRepo()
	record, _ := repo.Create(context.Background(), "abcd1234", "https://example.com")
	svc := NewURLService(repo, "http://localhost:8080")

	resp, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if resp.ID != "1" {
		t.Fatalf("expected id 1, got %s", resp.ID)
	}
	if resp.ShortURL != "http://localhost:8080/"+record.ShortCode {
		t.Fatalf("unexpected short url: %s", resp.ShortURL)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	svc := NewURLService(newMockRepo(), "http://localhost:8080")

	_, err := svc.Shorten(context.Background(), "not-a-url")
	if !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}
