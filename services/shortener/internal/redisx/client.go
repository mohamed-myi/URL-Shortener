package redisx

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"shrinkme/shortener/internal/models"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

const maxRetries = 5

// Publisher writes click events to a Redis Stream for downstream analytics consumption.
type Publisher struct {
	client *redis.Client
	stream string
	logger zerolog.Logger
}

// ConnectWithRetry dials Redis with exponential backoff, retrying up to 5 times.
func ConnectWithRetry(ctx context.Context, redisURL string, logger zerolog.Logger) (*redis.Client, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	var client *redis.Client
	for attempt := 1; attempt <= maxRetries; attempt++ {
		client = redis.NewClient(options)
		err = client.Ping(ctx).Err()
		if err == nil {
			return client, nil
		}

		logger.Warn().Err(err).Int("attempt", attempt).Msg("redis connection attempt failed")
		if attempt == maxRetries {
			break
		}

		backoff := time.Duration(1<<uint(attempt-1)) * 200 * time.Millisecond
		if waitErr := waitWithContext(ctx, backoff); waitErr != nil {
			return nil, waitErr
		}
	}

	return nil, errors.New("unable to connect to redis after retries")
}

// NewPublisher creates a Publisher that writes to the named stream.
func NewPublisher(client *redis.Client, stream string, logger zerolog.Logger) *Publisher {
	return &Publisher{client: client, stream: stream, logger: logger}
}

// PublishClickEvent serializes the event and appends it to the Redis Stream.
func (p *Publisher) PublishClickEvent(ctx context.Context, event models.ClickEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	if err := p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Values: map[string]any{
			"payload":    string(payload),
			"event_id":   event.EventID,
			"short_code": event.ShortCode,
			"timestamp":  event.Timestamp.UnixMilli(),
		},
	}).Err(); err != nil {
		return err
	}

	p.logger.Debug().
		Str("stream", p.stream).
		Str("event_id", event.EventID).
		Str("short_code", event.ShortCode).
		Msg("click event published")
	return nil
}

func (p *Publisher) Close() error {
	return p.client.Close()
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
