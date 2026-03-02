package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all environment-driven settings for the analytics service.
type Config struct {
	HTTPPort           string
	DatabaseURL        string
	RedisURL           string
	AnalyticsStream    string
	ConsumerGroup      string
	ConsumerName       string
	DLQStream          string
	PGMaxConns         int32
	ClickRetentionDays int
	CleanupInterval    time.Duration
	GeoIPDBPath        string
	LogLevel           string
	LogFilePath        string
}

// Load reads configuration from environment variables, applying defaults
// when a variable is unset.
func Load() Config {
	defaultConsumerName := "analytics-consumer"
	if hostname, err := os.Hostname(); err == nil && hostname != "" {
		defaultConsumerName = hostname
	}

	stream := getEnv("ANALYTICS_STREAM", "")
	if stream == "" {
		stream = getEnv("ANALYTICS_CHANNEL", "click_events")
	}

	dlqStream := getEnv("ANALYTICS_DLQ_STREAM", "")
	if dlqStream == "" {
		dlqStream = stream + "_dlq"
	}

	return Config{
		HTTPPort:           getEnv("HTTP_PORT", "8081"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://shrinkme:shrinkme123@localhost:5432/shrinkme?sslmode=disable"),
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379"),
		AnalyticsStream:    stream,
		ConsumerGroup:      getEnv("ANALYTICS_CONSUMER_GROUP", "analytics-workers"),
		ConsumerName:       getEnv("ANALYTICS_CONSUMER_NAME", defaultConsumerName),
		DLQStream:          dlqStream,
		PGMaxConns:         int32(getEnvInt("PG_MAX_CONNS", 25)),
		ClickRetentionDays: getEnvInt("CLICK_RETENTION_DAYS", 90),
		CleanupInterval:    time.Duration(getEnvInt("CLICK_CLEANUP_INTERVAL_MINUTES", 60)) * time.Minute,
		GeoIPDBPath:        getEnv("GEOIP_DB_PATH", ""),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		LogFilePath:        getEnv("LOG_FILE_PATH", ""),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
