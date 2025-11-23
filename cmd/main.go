package main

import (
	"avito/cmd/server"
	"avito/internal/logger"
	"avito/internal/metrics"
	"avito/internal/repository"
	"avito/internal/service"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	if err := logger.InitDev(); err != nil {
		panic(err)
	}

	log := logger.GetLogger()
	log.Info("Starting PR Review Service")

	if err := run(log); err != nil {
		log.Error("Fatal error", zap.Error(err))
		_ = logger.Log.Sync()
		os.Exit(1)
	}
}

func run(log *zap.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer func() {
		_ = logger.Log.Sync()
	}()

	metricsInstance := metrics.Init()
	log.Info("Metrics initialized")

	connStr := "host=postgres port=5432 user=postgres password=password dbname=pr_review_service sslmode=disable"
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return err
	}

	log.Info("Connected to database", zap.String("host", "postgres"))

	repo := repository.NewPostgresRepository(pool)
	svc := service.NewPRService(repo)
	srv := server.NewServer(svc)

	srv.Setup()
	srv.StartMetricsServer()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("Server starting on :8080")
		if err := srv.Run("8080"); err != nil {
			log.Error("Failed to start server", zap.Error(err))
		}
	}()

	<-sigChan
	log.Info("Shutdown signal received, closing connections")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := repo.Ping(shutdownCtx); err != nil {
		log.Error("Error during shutdown ping", zap.Error(err))
	}

	repo.Close()
	log.Info("Server stopped")
	_ = metricsInstance
	return nil
}
