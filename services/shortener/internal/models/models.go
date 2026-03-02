package models

import "time"

// URL is the persistent record for a shortened URL.
type URL struct {
	ID        int64     `json:"id"`
	ShortCode string    `json:"short_code"`
	LongURL   string    `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
}

// ShortenRequest is the JSON body accepted by POST /api/v1/shorten.
type ShortenRequest struct {
	// LongURL is the canonical API field.
	LongURL string `json:"long_url"`
	// URL is a backward-compatible alias accepted during migration.
	URL string `json:"url,omitempty"`
}

// ShortenResponse is the JSON body returned after a successful shorten operation.
type ShortenResponse struct {
	ShortURL  string `json:"short_url"`
	ID        string `json:"id"`
	ShortCode string `json:"short_code"`
}

// ErrorResponse is a standard JSON error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ClickEvent is the payload published to Redis Streams on each redirect.
type ClickEvent struct {
	EventID   string    `json:"event_id"`
	ShortCode string    `json:"short_code"`
	Timestamp time.Time `json:"timestamp"`
	Referrer  string    `json:"referrer"`
	IP        string    `json:"ip"`
}
