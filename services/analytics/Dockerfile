FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o analytics ./cmd/analytics

FROM alpine:3.20
RUN adduser -D -g '' appuser && apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/analytics /app/analytics
USER appuser
EXPOSE 8081
ENTRYPOINT ["/app/analytics"]
