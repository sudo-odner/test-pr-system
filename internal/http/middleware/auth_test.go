package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestAuthMiddleware(t *testing.T) {
	cfg := config.TokenConfig{
		AccessSecret:    []byte("access"),
		RefreshSecret:   []byte("refresh"),
		AccessTokenTTL:  time.Minute,
		RefreshTokenTTL: time.Hour,
	}
	log := zap.NewNop()
	mw := AuthMiddleware(cfg, log)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, ok := domain.AuthFromContext(r.Context())
		assert.True(t, ok)
		assert.NotEmpty(t, info.UserID)
		w.WriteHeader(http.StatusOK)
	})

	t.Run("success", func(t *testing.T) {
		userID := uuid.New()
		token, _, _ := jwt.GenerateToken(cfg, userID, domain.UserType)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		mw(nextHandler).ServeHTTP(w, req)

		assert.Equal(t, w.Code, http.StatusOK)
	})

	t.Run("no header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()

		mw(nextHandler).ServeHTTP(w, req)

		assert.Equal(t, w.Code, http.StatusUnauthorized)
		var resp handler.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, string(handler.CodeInvalidRequest), string(resp.Error.Code))
	})

	t.Run("invalid format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "InvalidToken")
		w := httptest.NewRecorder()

		mw(nextHandler).ServeHTTP(w, req)

		assert.Equal(t, w.Code, http.StatusBadRequest)
	})

	t.Run("token express or invalid", func(t *testing.T) {
		userID := uuid.New()
		token, _, _ := jwt.GenerateToken(config.TokenConfig{
			AccessSecret:    []byte("access"),
			RefreshSecret:   []byte("refresh"),
			AccessTokenTTL:  time.Second * 0,
			RefreshTokenTTL: time.Second * 0,
		}, userID, domain.UserType)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		mw(nextHandler).ServeHTTP(w, req)

		assert.Equal(t, w.Code, http.StatusUnauthorized)
		var resp handler.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, string(handler.CodeInvalidRequest), string(resp.Error.Code))
	})
}
