# Shortener Service

## Responsibilities
- Validate and shorten long URLs.
- Redirect short code requests to original URL.
- Publish click events to Redis stream `click_events`.

## Key Endpoints
- `POST /api/v1/shorten`
- `GET /{short_code}`
- `GET /health`

## Local Run
`go run ./cmd/shortener`

## Environment
- `HTTP_PORT`
- `BASE_URL`
- `DATABASE_URL`
- `REDIS_URL`
- `ANALYTICS_CHANNEL`
- `ANALYTICS_STREAM`
- `PG_MAX_CONNS`
- `RATE_LIMIT_PER_MINUTE`
- `LOG_LEVEL`
- `LOG_FILE_PATH`
