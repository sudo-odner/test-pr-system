package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/app"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/logger"
	"go.uber.org/zap"
)

// @title        Room Booking API
// @version      1.0
// @description  Сервис бронирования переговорок

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Сначала "Bearer <token>"

func main() {
	cfg := config.MustLoad()

	loggr, err := logger.New(logger.Env(cfg.Env))
	if err != nil {
		log.Fatalf("failed init to logger: %s", err.Error())
	}

	application, err := app.New(cfg, loggr)
	if err != nil {
		loggr.Fatal("failed to init app", zap.Error(err))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := application.Run(ctx); err != nil {
		loggr.Info("application terminated with error")
	} else {
		loggr.Debug("application terminated by OS signal")
	}

	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := application.Stop(ctx); err != nil {
		loggr.Error("application stop failed", zap.Error(err))
	}

	loggr.Info("application stopped")
}
