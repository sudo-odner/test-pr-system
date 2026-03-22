package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	AccessTokenType  TokenType = "access_token"
	RefreshTokenType TokenType = "refresh_token"
)

type Claim struct {
	UserID    uuid.UUID       `json:"user_id"`
	Role      domain.RoleType `json:"role"`
	TokenType TokenType       `json:"token_type"`
	jwt.RegisteredClaims
}

func genToken(userID uuid.UUID, role domain.RoleType, tokenType TokenType, ttl time.Duration, sign []byte) (string, error) {
	return jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		Claim{
			UserID:    userID,
			Role:      role,
			TokenType: tokenType,
			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			},
		},
	).SignedString(sign)
}

func GenerateToken(cfg config.TokenConfig, userID uuid.UUID, role domain.RoleType) (accessToken, refreshToken string, err error) {
	accessToken, err = genToken(userID, role, AccessTokenType, cfg.AccessTokenTTL, cfg.AccessSecret)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign access token: %w", err)
	}
	refreshToken, err = genToken(userID, role, RefreshTokenType, cfg.RefreshTokenTTL, cfg.RefreshSecret)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return accessToken, refreshToken, nil
}

func RefreshToken(cfg config.TokenConfig, oldRefreshToken string) (accessToken, refreshToken string, err error) {
	var expectedType = RefreshTokenType

	var claim Claim
	token, err := jwt.ParseWithClaims(oldRefreshToken, &claim, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unsupporting signing method: %v", t.Header["alg"])
		}
		return cfg.RefreshSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return "", "", domain.ErrTokenExpired
		}
		return "", "", fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}

	if !token.Valid || claim.TokenType != expectedType {
		return "", "", domain.ErrInvalidToken
	}

	return GenerateToken(cfg, claim.UserID, claim.Role)
}

func ValidateAccessToken(cfg config.TokenConfig, accessToken string) (*Claim, error) {
	var expectedType = AccessTokenType

	var claim Claim
	token, err := jwt.ParseWithClaims(accessToken, &claim, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unsupporting signing method: %v", t.Header["alg"])
		}
		return cfg.AccessSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.ErrTokenExpired
		}
		return &claim, fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}

	if !token.Valid || claim.TokenType != expectedType {
		return nil, domain.ErrInvalidToken
	}

	return &claim, nil
}
