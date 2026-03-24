package auth

import (
	"context"
	"net/http"

	"go.uber.org/zap"
)

type AuthUsecase interface {
	Login()
	Register()
	DumpyLogin()
}

type AuthHandler struct {
	log    *zap.Logger
	authUS AuthUsecase
}

func New(log *zap.Logger, authUsecase AuthUsecase) *AuthHandler {
	return &AuthHandler{
		log:    log,
		authUS: authUsecase,
	}
}

func (h *AuthHandler) Login(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}

func (h *AuthHandler) Register(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}

func (h *AuthHandler) DummyLogin(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}
