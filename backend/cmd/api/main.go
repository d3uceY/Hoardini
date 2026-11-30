package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"github.com/d3uceY/Hoardini/backend/internal/app"
	"github.com/d3uceY/Hoardini/backend/internal/config"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.App.Env)
	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Error("application startup failed", "error", err)
		os.Exit(1)
	}

	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("api starting",
		"app", cfg.App.Name,
		"env", cfg.App.Env,
		"addr", ":"+cfg.App.Port,
		"redis_shared_limiter", cfg.Redis.URL != "",
	)

	listenErr := application.HTTP.Listen(":"+cfg.App.Port, fiber.ListenConfig{
		GracefulContext:       shutdownSignal,
		ShutdownTimeout:       cfg.App.ShutdownTimeout,
		DisableStartupMessage: true,
	})

	if closeErr := application.Close(); closeErr != nil {
		logger.Error("application cleanup failed", "error", closeErr)
	}

	if listenErr != nil && !errors.Is(listenErr, context.Canceled) {
		logger.Error("api stopped with an error", "error", listenErr)
		os.Exit(1)
	}
	logger.Info("api stopped")
}

func newLogger(env string) *slog.Logger {
	options := &slog.HandlerOptions{Level: slog.LevelInfo}
	if env == "production" {
		return slog.New(slog.NewJSONHandler(os.Stdout, options))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, options))
}
