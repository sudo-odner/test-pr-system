package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/validation"
	"github.com/go-chi/render"
	"go.uber.org/zap"
)

type AuthUsecase interface {
	Login(ctx context.Context, email, passowrd string) (token string, err error)
	Register(ctx context.Context, newUser domain.CreateUser) (user domain.User, err error)
	DumpyLogin(ctx context.Context, role string) (token string, err error)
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
		var req LoginReq

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.log.Debug("invalid JSON", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if err := validation.Validate.Struct(&req); err != nil {
			h.log.Debug("validation faild", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		token, err := h.authUS.Login(ctx, req.Email, req.Password)
		if err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				h.log.Info("user not found")
				handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, LoginResp{
			Token: token,
		})
	}
}

func (h *AuthHandler) Register(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterReq

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.log.Debug("invalid JSON", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if err := validation.Validate.Struct(&req); err != nil {
			h.log.Debug("validation faild", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		user, err := h.authUS.Register(ctx, domain.CreateUser{
			Email:    req.Email,
			Password: req.Password,
			Role:     domain.RoleType(req.Role),
		})
		if err != nil {
			if errors.Is(err, domain.ErrUserAlreadyExists) {
				h.log.Debug("user already exists")
				handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, RegisterResp{
			User: User{
				ID:        user.ID.String(),
				Email:     user.Email,
				Role:      string(user.Role),
				CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			},
		})
	}
}

func (h *AuthHandler) DummyLogin(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req DummyLoginReq

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.log.Debug("invalid JSON", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if err := validation.Validate.Struct(&req); err != nil {
			h.log.Debug("validation faild", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		token, err := h.authUS.DumpyLogin(ctx, req.Role)
		if err != nil {
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, DummyLoginResp{
			Token: token,
		})
	}
}
