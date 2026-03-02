package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shrinkme/analytics/internal/api"
	"shrinkme/analytics/internal/config"
	"shrinkme/analytics/internal/consumer"
	"shrinkme/analytics/internal/db"
	"shrinkme/analytics/internal/geo"
	"shrinkme/analytics/internal/logging"
	"shrinkme/analytics/internal/service"
	"shrinkme/analytics/internal/worker"
)

func main() {
	cfg := config.Load()

	logger, closeLog, err := logging.New("analytics", cfg.LogLevel, cfg.LogFilePath)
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

	redisClient, err := consumer.ConnectWithRetry(rootCtx, cfg.RedisURL, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer func() {
		_ = redisClient.Close()
	}()

	geoResolver := geo.NewResolver(cfg.GeoIPDBPath, logger)
	defer func() {
		_ = geoResolver.Close()
	}()

	repo := db.NewPostgresAnalyticsRepository(pool, cfg.ClickRetentionDays)
	processor := worker.NewEventProcessor(repo, geoResolver, logger)
	eventConsumer := consumer.NewEventConsumer(
		redisClient,
		cfg.AnalyticsStream,
		cfg.ConsumerGroup,
		cfg.ConsumerName,
		cfg.DLQStream,
		processor,
		logger,
	)
	analyticsService := service.NewAnalyticsService(repo)
	handler := api.NewHandler(analyticsService, logger)

	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 2)

	go func() {
		logger.Info().Str("port", cfg.HTTPPort).Msg("analytics service started")
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	go func() {
		if consumeErr := eventConsumer.Run(rootCtx); consumeErr != nil && !errors.Is(consumeErr, context.Canceled) {
			errCh <- consumeErr
		}
	}()

	go worker.StartCleanupLoop(rootCtx, repo, cfg.CleanupInterval, cfg.ClickRetentionDays, logger)

	select {
	case <-rootCtx.Done():
		logger.Info().Msg("shutdown signal received")
	case runErr := <-errCh:
		logger.Error().Err(runErr).Msg("analytics service stopped unexpectedly")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("failed to shutdown http server gracefully")
	}

	logger.Info().Msg("analytics service stopped")
}
