package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shrinkme/shortener/internal/api"
	"shrinkme/shortener/internal/config"
	"shrinkme/shortener/internal/db"
	"shrinkme/shortener/internal/logging"
	"shrinkme/shortener/internal/middleware"
	"shrinkme/shortener/internal/redisx"
	"shrinkme/shortener/internal/service"
)

func main() {
	cfg := config.Load()

	logger, closeLog, err := logging.New("shortener", cfg.LogLevel, cfg.LogFilePath)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = closeLog()
	}()

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.ConnectWithRetry(rootCtx, cfg.DatabaseURL, cfg.PGMaxConns, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer pool.Close()

	if err := db.EnsureSchema(rootCtx, pool); err != nil {
		logger.Fatal().Err(err).Msg("failed to ensure postgres schema")
	}

	redisClient, err := redisx.ConnectWithRetry(rootCtx, cfg.RedisURL, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer func() {
		_ = redisClient.Close()
	}()

	repo := db.NewPostgresURLRepository(pool)
	urlService := service.NewURLService(repo, cfg.BaseURL)
	publisher := redisx.NewPublisher(redisClient, cfg.AnalyticsStream, logger)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitPerMinute, time.Minute, redisClient, logger)
	handler := api.NewHandler(urlService, publisher, logger)

	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler.Router(rateLimiter.Middleware),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info().Str("port", cfg.HTTPPort).Msg("shortener service started")
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	select {
	case <-rootCtx.Done():
		logger.Info().Msg("shutdown signal received")
	case serveErr := <-errCh:
		logger.Error().Err(serveErr).Msg("http server stopped unexpectedly")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("failed to shutdown http server gracefully")
	}

	logger.Info().Msg("shortener service stopped")
}
