package config

import (
	"os"
	"strconv"
)

// Config holds all environment-driven settings for the shortener service.
type Config struct {
	HTTPPort           string
	BaseURL            string
	DatabaseURL        string
	RedisURL           string
	AnalyticsStream    string
	PGMaxConns         int32
	RateLimitPerMinute int
	LogLevel           string
	LogFilePath        string
}

// Load reads configuration from environment variables, applying defaults
// when a variable is unset.
func Load() Config {
	stream := getEnv("ANALYTICS_STREAM", "")
	if stream == "" {
		stream = getEnv("ANALYTICS_CHANNEL", "click_events")
	}

	return Config{
		HTTPPort:           getEnv("HTTP_PORT", "8080"),
		BaseURL:            getEnv("BASE_URL", "http://localhost:8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://shrinkme:shrinkme123@localhost:5432/shrinkme?sslmode=disable"),
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379"),
		AnalyticsStream:    stream,
		PGMaxConns:         int32(getEnvInt("PG_MAX_CONNS", 25)),
		RateLimitPerMinute: getEnvInt("RATE_LIMIT_PER_MINUTE", 100),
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
