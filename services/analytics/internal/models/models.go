package models

import "time"

// ClickEvent represents a single redirect interaction consumed from the stream.
type ClickEvent struct {
	EventID   string    `json:"event_id"`
	ShortCode string    `json:"short_code"`
	Timestamp time.Time `json:"timestamp"`
	Referrer  string    `json:"referrer"`
	IP        string    `json:"ip"`
}

// GeoData holds IP-derived geographic metadata for a click event.
type GeoData struct {
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	City        string `json:"city"`
}

// SummaryItem is one row in the analytics summary response.
type SummaryItem struct {
	ShortCode      string         `json:"short_code"`
	TotalClicks    int            `json:"total_clicks"`
	LastUpdate     time.Time      `json:"last_update"`
	ReferrerCounts map[string]int `json:"referrer_counts"`
}

// TimeSeriesPoint pairs an hourly bucket with a click count.
type TimeSeriesPoint struct {
	Hour   time.Time `json:"hour"`
	Clicks int       `json:"clicks"`
}

// DistributionItem is a key-count pair used for geo and referrer breakdowns.
type DistributionItem struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// DetailResponse is the full analytics payload for a single short code.
type DetailResponse struct {
	ShortCode            string             `json:"short_code"`
	TotalClicks          int                `json:"total_clicks"`
	ClicksPerHour        []TimeSeriesPoint  `json:"clicks_per_hour"`
	GeoDistribution      []DistributionItem `json:"geo_distribution"`
	ReferrerDistribution []DistributionItem `json:"referrer_distribution"`
}
