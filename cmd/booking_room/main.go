package main

import (
	"log"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/logger"
)

func main() {
	cfg := config.MustLoad()
	logger, err := logger.New(logger.Env(cfg.Env))
	if err != nil {
		log.Fatalf("faild init logger: %s", err.Error())
	}

	// TODO: init application
	// TODO: graceful shutdown
}
