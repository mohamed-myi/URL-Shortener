package consumer

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

const maxRetries = 5

const (
	defaultGroup       = "analytics-workers"
	defaultConsumer    = "analytics-consumer"
	defaultDLQSuffix   = "_dlq"
	defaultReadCount   = 100
	defaultReadBlock   = 5 * time.Second
	defaultClaimIdle   = 45 * time.Second
	defaultMaxAttempts = 5
)

// Processor handles a single deserialized event payload.
type Processor interface {
	Process(ctx context.Context, payload []byte) error
}

// EventConsumer reads from a Redis Stream via a consumer group, dispatches
// payloads to a Processor, and manages retries with a dead-letter queue.
type EventConsumer struct {
	client      *redis.Client
	stream      string
	group       string
	consumer    string
	dlqStream   string
	processor   Processor
	logger      zerolog.Logger
	readCount   int64
	block       time.Duration
	claimIdle   time.Duration
	maxAttempts int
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

// NewEventConsumer builds a consumer that reads from stream under the given
// group. Failed messages are retried up to 5 times before being sent to
// the dead-letter queue.
func NewEventConsumer(
	client *redis.Client,
	stream string,
	group string,
	consumerName string,
	dlqStream string,
	processor Processor,
	logger zerolog.Logger,
) *EventConsumer {
	stream = strings.TrimSpace(stream)
	if stream == "" {
		stream = "click_events"
	}
	if strings.TrimSpace(group) == "" {
		group = defaultGroup
	}
	if strings.TrimSpace(consumerName) == "" {
		consumerName = defaultConsumer
	}
	if strings.TrimSpace(dlqStream) == "" {
		dlqStream = stream + defaultDLQSuffix
	}

	return &EventConsumer{
		client:      client,
		stream:      stream,
		group:       group,
		consumer:    consumerName,
		dlqStream:   dlqStream,
		processor:   processor,
		logger:      logger,
		readCount:   defaultReadCount,
		block:       defaultReadBlock,
		claimIdle:   defaultClaimIdle,
		maxAttempts: defaultMaxAttempts,
	}
}

// Run enters the read loop, processing new messages and periodically
// reclaiming idle pending entries. It blocks until ctx is cancelled.
func (c *EventConsumer) Run(ctx context.Context) error {
	if err := c.ensureGroup(ctx); err != nil {
		return err
	}

	c.logger.Info().
		Str("stream", c.stream).
		Str("group", c.group).
		Str("consumer", c.consumer).
		Msg("redis stream consumer started")

	lastClaim := time.Now().Add(-c.claimIdle)

	for {
		if time.Since(lastClaim) >= c.claimIdle {
			if err := c.claimPending(ctx); err != nil && !errors.Is(err, context.Canceled) {
				c.logger.Error().Err(err).Msg("failed to claim pending stream messages")
			}
			lastClaim = time.Now()
		}

		if err := c.readNew(ctx); err != nil && !errors.Is(err, context.Canceled) {
			if strings.Contains(err.Error(), "NOGROUP") {
				if ensureErr := c.ensureGroup(ctx); ensureErr != nil {
					c.logger.Error().Err(ensureErr).Msg("failed to recreate consumer group")
				}
				continue
			}
			c.logger.Error().Err(err).Msg("stream read failed")
			if waitErr := waitWithContext(ctx, 500*time.Millisecond); waitErr != nil {
				return nil
			}
		}

		select {
		case <-ctx.Done():
			return nil
		default:
		}
	}
}

func (c *EventConsumer) ensureGroup(ctx context.Context) error {
	err := c.client.XGroupCreateMkStream(ctx, c.stream, c.group, "$").Err()
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "BUSYGROUP") {
		return nil
	}
	return err
}

func (c *EventConsumer) readNew(ctx context.Context) error {
	result, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    c.group,
		Consumer: c.consumer,
		Streams:  []string{c.stream, ">"},
		Count:    c.readCount,
		Block:    c.block,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return err
	}

	for _, stream := range result {
		for _, message := range stream.Messages {
			if processErr := c.processMessage(ctx, message); processErr != nil {
				c.logger.Error().
					Err(processErr).
					Str("message_id", message.ID).
					Msg("failed to process stream message")
			}
		}
	}
	return nil
}

func (c *EventConsumer) claimPending(ctx context.Context) error {
	start := "0-0"
	for {
		messages, nextStart, err := c.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
			Stream:   c.stream,
			Group:    c.group,
			Consumer: c.consumer,
			MinIdle:  c.claimIdle,
			Start:    start,
			Count:    c.readCount,
		}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil
			}
			return err
		}

		for _, message := range messages {
			if processErr := c.processMessage(ctx, message); processErr != nil {
				c.logger.Error().
					Err(processErr).
					Str("message_id", message.ID).
					Msg("failed to process claimed stream message")
			}
		}

		if nextStart == "0-0" || nextStart == start || len(messages) == 0 {
			return nil
		}
		start = nextStart
	}
}

func (c *EventConsumer) processMessage(ctx context.Context, message redis.XMessage) error {
	payload, attempts := decodeMessage(message)
	if payload == "" {
		c.logger.Warn().
			Str("message_id", message.ID).
			Msg("stream message missing payload; acknowledging")
		return c.ack(ctx, message.ID)
	}

	if err := c.processor.Process(ctx, []byte(payload)); err != nil {
		return c.retryOrDLQ(ctx, message, payload, attempts, err)
	}

	return c.ack(ctx, message.ID)
}

func (c *EventConsumer) retryOrDLQ(
	ctx context.Context,
	message redis.XMessage,
	payload string,
	attempts int,
	processErr error,
) error {
	nextAttempt := attempts + 1

	if nextAttempt >= c.maxAttempts {
		if err := c.client.XAdd(ctx, &redis.XAddArgs{
			Stream: c.dlqStream,
			Values: map[string]any{
				"payload":     payload,
				"attempts":    nextAttempt,
				"error":       processErr.Error(),
				"source_id":   message.ID,
				"failed_at":   time.Now().UTC().Format(time.RFC3339Nano),
				"source":      c.stream,
				"consumer":    c.consumer,
				"consumer_gp": c.group,
			},
		}).Err(); err != nil {
			return fmt.Errorf("move to dlq: %w", err)
		}

		if err := c.ack(ctx, message.ID); err != nil {
			return err
		}

		c.logger.Error().
			Str("message_id", message.ID).
			Int("attempts", nextAttempt).
			Str("dlq_stream", c.dlqStream).
			Err(processErr).
			Msg("message moved to DLQ")
		return nil
	}

	if err := c.client.XAdd(ctx, &redis.XAddArgs{
		Stream: c.stream,
		Values: map[string]any{
			"payload":     payload,
			"attempts":    nextAttempt,
			"last_error":  processErr.Error(),
			"requeued_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}).Err(); err != nil {
		return fmt.Errorf("requeue failed: %w", err)
	}

	if err := c.ack(ctx, message.ID); err != nil {
		return err
	}

	c.logger.Warn().
		Str("message_id", message.ID).
		Int("attempts", nextAttempt).
		Err(processErr).
		Msg("message requeued after processor failure")
	return nil
}

func (c *EventConsumer) ack(ctx context.Context, messageID string) error {
	return c.client.XAck(ctx, c.stream, c.group, messageID).Err()
}

func decodeMessage(message redis.XMessage) (payload string, attempts int) {
	payload = stringifyValue(message.Values["payload"])
	attempts = intValue(message.Values["attempts"])
	return payload, attempts
}

func stringifyValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	default:
		if value == nil {
			return ""
		}
		return fmt.Sprint(value)
	}
}

func intValue(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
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
