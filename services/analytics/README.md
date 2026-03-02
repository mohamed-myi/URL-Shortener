# Analytics Service

## Responsibilities
- Consume click events from Redis Streams consumer groups.
- Persist raw click events with idempotency keys.
- Provide summary and detail analytics APIs.
- Cleanup raw events older than retention window.

## Key Endpoints
- `GET /api/v1/analytics/summary`
- `GET /api/v1/analytics/{short_code}`
- `GET /health`

## Local Run
`go run ./cmd/analytics`

## Environment
- `HTTP_PORT`
- `DATABASE_URL`
- `REDIS_URL`
- `ANALYTICS_CHANNEL`
- `ANALYTICS_STREAM`
- `ANALYTICS_CONSUMER_GROUP`
- `ANALYTICS_CONSUMER_NAME`
- `ANALYTICS_DLQ_STREAM`
- `PG_MAX_CONNS`
- `CLICK_RETENTION_DAYS`
- `CLICK_CLEANUP_INTERVAL_MINUTES`
- `GEOIP_DB_PATH`
- `LOG_LEVEL`
- `LOG_FILE_PATH`
