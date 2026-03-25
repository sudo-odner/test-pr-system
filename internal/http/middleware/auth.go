package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/jwt"
	"go.uber.org/zap"
)

func AuthMiddleware(cfg config.TokenConfig, log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(handler.ErrorResponse{
					Error: handler.ErrorDetail{
						Code:    handler.CodeInvalidRequest,
						Message: "invalid request",
					},
				})
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(handler.ErrorResponse{
					Error: handler.ErrorDetail{
						Code:    handler.CodeInvalidRequest,
						Message: "invalid request",
					},
				})
				return
			}

			claims, err := jwt.ValidateAccessToken(cfg, parts[1])
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				if errors.Is(err, domain.ErrTokenExpired) || errors.Is(err, domain.ErrInvalidToken) {
					log.Info("token expired or invalid", zap.Error(err))
					w.WriteHeader(http.StatusUnauthorized)
					json.NewEncoder(w).Encode(handler.ErrorResponse{
						Error: handler.ErrorDetail{
							Code:    handler.CodeInvalidRequest,
							Message: "invalid request",
						},
					})
					return
				}
				log.Info("failed to parce token", zap.Error(err))
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(handler.ErrorResponse{
					Error: handler.ErrorDetail{
						Code:    handler.CodeInternalError,
						Message: "internal server error",
					},
				})
				return
			}

			info := domain.AuthInfo{
				UserID: claims.UserID,
				Role:   claims.Role,
			}

			ctx := domain.ContextWithAuth(r.Context(), info)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
