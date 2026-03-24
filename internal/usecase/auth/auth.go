package auth

import (
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"go.uber.org/zap"
)

type AuthRepository interface{}

type AuthUsecase struct {
	cfgToken config.TokenConfig
	log      *zap.Logger
	authR    AuthRepository
}

func New(cfg config.TokenConfig, log *zap.Logger, authR AuthRepository) *AuthUsecase {
	return &AuthUsecase{
		cfgToken: cfg,
		log:      log,
		authR:    authR,
	}
}
