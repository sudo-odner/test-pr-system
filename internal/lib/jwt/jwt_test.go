package jwt

import (
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestJWT(t *testing.T) {
	cfg := config.TokenConfig{
		AccessSecret:    []byte("access"),
		RefreshSecret:   []byte("refresh"),
		AccessTokenTTL:  time.Minute,
		RefreshTokenTTL: time.Hour,
	}
	userID := uuid.New()
	role := domain.UserType

	t.Run("generate and validate", func(t *testing.T) {
		access, refresh, err := GenerateToken(cfg, userID, role)
		assert.NoError(t, err)
		assert.NotEmpty(t, access)
		assert.NotEmpty(t, refresh)

		claims, err := ValidateAccessToken(cfg, access)
		assert.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, role, claims.Role)
	})

	t.Run("refresh", func(t *testing.T) {
		_, refresh, _ := GenerateToken(cfg, userID, role)
		newAccess, newRefresh, err := RefreshToken(cfg, refresh)
		assert.NoError(t, err)
		assert.NotEmpty(t, newAccess)
		assert.NotEmpty(t, newRefresh)
	})

	t.Run("invalid token", func(t *testing.T) {
		claims, err := ValidateAccessToken(cfg, "invalid")
		assert.Error(t, err)
		assert.Nil(t, claims)
	})
}
