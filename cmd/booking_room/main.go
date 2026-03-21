package main

import (
	"log"
	"os"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/app"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/logger"
)

func main() {
	cfg := config.MustLoad()
	logger, err := logger.New(logger.Env(cfg.Env))
	if err != nil {
		log.Fatalf("faild init logger: %s", err.Error())
	}
	application, err := app.New(cfg, logger)
	if err != nil {
		os.Exit(1)
	}
	if err := application.Run(); err != nil {
		os.Exit(1)
	}
	// TODO: graceful shutdown
}
