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
	Register(ctx context.Context, newUser domain.CreateUser) (user *domain.User, err error)
	DummyLogin(ctx context.Context, role domain.RoleType) (token string, err error)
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

// Login godoc
// @Summary Авторизация по email и паролю
// @Description Авторизует пользователя по email и паролю, возвращает JWT. Доступен без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Данные для входа"
// @Success 200 {object} LoginResponse
// @Failure 401 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest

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

		token, err := h.authUS.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidCredentials) {
				h.log.Debug("invalid credentials")
				handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
				return
			}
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
		render.JSON(w, r, LoginResponse{
			Token: token,
		})
	}
}

// Register godoc
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя и возвращает его данные. Доступен без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Данные для регистрации"
// @Success 201 {object} RegisterResponse
// @Failure 400 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterRequest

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

		user, err := h.authUS.Register(r.Context(), domain.CreateUser{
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
		render.JSON(w, r, RegisterResponse{
			User: User{
				ID:        user.ID.String(),
				Email:     user.Email,
				Role:      string(user.Role),
				CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			},
		})
	}
}

// DummyLogin godoc
// @Summary Получить тестовый JWT по роли
// @Description Выдаёт тестовый JWT для указанной роли (admin / user). Доступен без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body DummyLoginRequest true "Роль пользователя"
// @Success 200 {object} DummyLoginResponse
// @Failure 400 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req DummyLoginRequest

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

		token, err := h.authUS.DummyLogin(r.Context(), domain.RoleType(req.Role))
		if err != nil {
			if errors.Is(err, domain.ErrInvalidCredentials) {
				h.log.Debug("invalid credentials")
				handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, DummyLoginResponse{
			Token: token,
		})
	}
}
