package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type mockAuthUsecase struct {
	mock.Mock
}

func (m *mockAuthUsecase) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.Error(1)
}

func (m *mockAuthUsecase) Register(ctx context.Context, newUser domain.CreateUser) (*domain.User, error) {
	args := m.Called(ctx, newUser)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockAuthUsecase) DummyLogin(ctx context.Context, role domain.RoleType) (string, error) {
	args := m.Called(ctx, role)
	return args.String(0), args.Error(1)
}

func TestAuthHandler_Login(t *testing.T) {
	uc := new(mockAuthUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		reqBody, _ := json.Marshal(LoginRequest{Email: "test@test.com", Password: "password"})
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Login", mock.Anything, "test@test.com", "password").Return("token", nil).Once()

		h.Login()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp LoginResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, "token", resp.Token)
		uc.AssertExpectations(t)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader([]byte("invalid")))
		w := httptest.NewRecorder()

		h.Login()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation failed", func(t *testing.T) {
		reqBody, _ := json.Marshal(LoginRequest{Email: "invalid", Password: ""})
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		h.Login()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		reqBody, _ := json.Marshal(LoginRequest{Email: "test@test.com", Password: "password"})
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Login", mock.Anything, "test@test.com", "password").Return("", domain.ErrInvalidCredentials).Once()

		h.Login()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		reqBody, _ := json.Marshal(LoginRequest{Email: "test@test.com", Password: "password"})
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Login", mock.Anything, "test@test.com", "password").Return("", domain.ErrUserNotFound).Once()

		h.Login()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("internal error", func(t *testing.T) {
		reqBody, _ := json.Marshal(LoginRequest{Email: "test@test.com", Password: "password"})
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Login", mock.Anything, "test@test.com", "password").Return("", errors.New("something")).Once()

		h.Login()(w, req)
		assert.Equal(t, w.Code, http.StatusInternalServerError)
		var resp handler.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, handler.CodeInternalError, resp.Error.Code)
		uc.AssertExpectations(t)
	})
}

func TestAuthHandler_Register(t *testing.T) {
	uc := new(mockAuthUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		reqBody, _ := json.Marshal(RegisterRequest{Email: "test@test.com", Password: "password", Role: "user"})
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		user := &domain.User{ID: uuid.New(), Email: "test@test.com", Role: domain.UserType}
		uc.On("Register", mock.Anything, mock.Anything).Return(user, nil).Once()

		h.Register()(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader([]byte("invalid")))
		w := httptest.NewRecorder()

		h.Register()(w, req)
		assert.Equal(t, w.Code, http.StatusBadRequest)
		uc.AssertExpectations(t)
	})

	t.Run("validation failed", func(t *testing.T) {
		reqBody, _ := json.Marshal(RegisterRequest{Email: "invalid", Password: "", Role: "invalid"})
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		h.Register()(w, req)
		assert.Equal(t, w.Code, http.StatusBadRequest)
		uc.AssertExpectations(t)
	})

	t.Run("already exists", func(t *testing.T) {
		reqBody, _ := json.Marshal(RegisterRequest{Email: "test@test.com", Password: "password", Role: "user"})
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Register", mock.Anything, mock.Anything).Return(nil, domain.ErrUserAlreadyExists).Once()

		h.Register()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("internal error", func(t *testing.T) {
		reqBody, _ := json.Marshal(RegisterRequest{Email: "test@test.com", Password: "password", Role: "user"})
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("Register", mock.Anything, mock.Anything).Return(nil, errors.New("something")).Once()

		h.Register()(w, req)
		assert.Equal(t, w.Code, http.StatusInternalServerError)
		var resp handler.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, handler.CodeInternalError, resp.Error.Code)
		uc.AssertExpectations(t)
	})
}

func TestAuthHandler_DummyLogin(t *testing.T) {
	uc := new(mockAuthUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		reqBody, _ := json.Marshal(DummyLoginRequest{Role: "user"})
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("DummyLogin", mock.Anything, domain.UserType).Return("token", nil).Once()

		h.DummyLogin()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp DummyLoginResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, "token", resp.Token)
		uc.AssertExpectations(t)
	})

	t.Run("invalid role", func(t *testing.T) {
		reqBody, _ := json.Marshal(DummyLoginRequest{Role: "invalid"})
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		h.DummyLogin()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		reqBody, _ := json.Marshal(DummyLoginRequest{Role: "user"})
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		uc.On("DummyLogin", mock.Anything, domain.UserType).Return("", domain.ErrInvalidCredentials).Once()

		h.DummyLogin()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader([]byte("invalid")))
		w := httptest.NewRecorder()

		h.DummyLogin()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		reqBody, _ := json.Marshal(DummyLoginRequest{Role: "admin"})
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader([]byte(reqBody)))
		w := httptest.NewRecorder()

		uc.On("DummyLogin", context.Background(), domain.AdminType).Return("", errors.New("something")).Once()

		h.DummyLogin()(w, req)
		assert.Equal(t, w.Code, http.StatusInternalServerError)
		var resp handler.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, handler.CodeInternalError, resp.Error.Code)
		uc.AssertExpectations(t)
	})
}
