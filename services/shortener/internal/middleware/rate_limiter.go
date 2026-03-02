package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// RateLimiter enforces per-IP request limits using Redis when available,
// falling back to an in-memory sliding window when Redis is unreachable.
type RateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	clients     map[string]*clientWindow
	lastCleanup time.Time

	client *redis.Client
	prefix string
	logger zerolog.Logger
}

type clientWindow struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter creates a limiter that allows up to limit requests per window.
// Pass a nil client to use only in-memory tracking.
func NewRateLimiter(limit int, window time.Duration, client *redis.Client, logger zerolog.Logger) *RateLimiter {
	if limit <= 0 {
		limit = 100
	}
	if window <= 0 {
		window = time.Minute
	}

	return &RateLimiter{
		limit:       limit,
		window:      window,
		clients:     make(map[string]*clientWindow),
		lastCleanup: time.Now(),
		client:      client,
		prefix:      "rate_limit",
		logger:      logger,
	}
}

// Middleware returns an http.Handler that rejects requests exceeding the rate limit.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := ExtractClientIP(r)
		if ip == "" {
			ip = "unknown"
		}

		if !rl.allow(r.Context(), routeScope(r.URL.Path), ip, time.Now()) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "rate limit exceeded",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func routeScope(path string) string {
	if strings.HasPrefix(path, "/api/v1/shorten") {
		return "shorten"
	}
	return "redirect"
}

func (rl *RateLimiter) allow(ctx context.Context, scope, ip string, now time.Time) bool {
	if rl.client != nil {
		return rl.allowDistributed(ctx, scope, ip, now)
	}
	return rl.allowInMemory(scope+":"+ip, now)
}

func (rl *RateLimiter) allowDistributed(ctx context.Context, scope, ip string, now time.Time) bool {
	bucketSeconds := int64(rl.window.Seconds())
	if bucketSeconds <= 0 {
		bucketSeconds = 60
	}
	bucket := now.Unix() / bucketSeconds
	key := fmt.Sprintf("%s:%s:%s:%d", rl.prefix, scope, ip, bucket)

	count, err := rl.client.Incr(ctx, key).Result()
	if err != nil {
		rl.logger.Warn().Err(err).Str("key", key).Msg("rate limiter redis increment failed; allowing request")
		return true
	}

	if count == 1 {
		if expireErr := rl.client.Expire(ctx, key, rl.window+time.Second).Err(); expireErr != nil {
			rl.logger.Warn().Err(expireErr).Str("key", key).Msg("rate limiter redis expire failed")
		}
	}

	return count <= int64(rl.limit)
}

func (rl *RateLimiter) allowInMemory(clientKey string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) > rl.window {
		for key, window := range rl.clients {
			if now.After(window.resetAt.Add(rl.window)) {
				delete(rl.clients, key)
			}
		}
		rl.lastCleanup = now
	}

	window, ok := rl.clients[clientKey]
	if !ok || now.After(window.resetAt) {
		rl.clients[clientKey] = &clientWindow{count: 1, resetAt: now.Add(rl.window)}
		return true
	}

	if window.count >= rl.limit {
		return false
	}

	window.count++
	return true
}

// ExtractClientIP reads the client IP from X-Forwarded-For, X-Real-IP, or
// the connection remote address, in that priority order.
func ExtractClientIP(r *http.Request) string {
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}

	realIP := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if net.ParseIP(realIP) != nil {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		if net.ParseIP(r.RemoteAddr) != nil {
			return r.RemoteAddr
		}
		return ""
	}

	if net.ParseIP(host) != nil {
		return host
	}
	return ""
}
