FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o shortener ./cmd/shortener

FROM alpine:3.20
RUN adduser -D -g '' appuser && apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/shortener /app/shortener
USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/shortener"]
