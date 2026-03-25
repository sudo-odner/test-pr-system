package auth

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/hash"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type mockAuthRepo struct {
	mock.Mock
}

func (m *mockAuthRepo) CreateUser(ctx context.Context, newUser domain.CreateUser) (*domain.User, error) {
	args := m.Called(ctx, newUser)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockAuthRepo) GetUserByEmailWithPassword(ctx context.Context, email string) (*domain.User, string, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.String(1), args.Error(2)
	}
	return args.Get(0).(*domain.User), args.String(1), args.Error(2)
}

var testCfg = config.TokenConfig{
	AccessSecret:    []byte("access"),
	RefreshSecret:   []byte("refresh"),
	AccessTokenTTL:  time.Hour,
	RefreshTokenTTL: time.Hour * 24,
}

func TestAuthUsecase_Login(t *testing.T) {
	repo := new(mockAuthRepo)
	uc := New(testCfg, zap.NewNop(), repo)
	ctx := context.Background()

	email := "test@test.com"
	password := "password"
	hashedPassword, _ := hash.Hash(password)
	user := &domain.User{
		ID:    uuid.New(),
		Email: email,
		Role:  domain.UserType,
	}

	t.Run("success", func(t *testing.T) {
		repo.On("GetUserByEmailWithPassword", ctx, email).Return(user, hashedPassword, nil).Once()

		token, err := uc.Login(ctx, email, password)

		assert.NoError(t, err)
		assert.NotEmpty(t, token)
		repo.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		repo.On("GetUserByEmailWithPassword", ctx, email).Return(nil, "", domain.ErrUserNotFound).Once()

		token, err := uc.Login(ctx, email, password)

		assert.Error(t, err)
		assert.Empty(t, token)
		repo.AssertExpectations(t)
	})

	t.Run("incorrect password", func(t *testing.T) {
		repo.On("GetUserByEmailWithPassword", ctx, email).Return(user, hashedPassword, nil).Once()

		token, err := uc.Login(ctx, email, "wrong")

		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
		assert.Empty(t, token)
		repo.AssertExpectations(t)
	})
}

func TestAuthUsecase_Register(t *testing.T) {
	repo := new(mockAuthRepo)
	uc := New(testCfg, zap.NewNop(), repo)
	ctx := context.Background()

	newUser := domain.CreateUser{
		Email:    "new@test.com",
		Password: "password",
		Role:     domain.UserType,
	}
	user := &domain.User{
		ID:    uuid.New(),
		Email: newUser.Email,
		Role:  newUser.Role,
	}

	t.Run("success", func(t *testing.T) {
		repo.On("CreateUser", ctx, mock.MatchedBy(func(u domain.CreateUser) bool {
			return u.Email == newUser.Email && hash.Compare(newUser.Password, u.Password)
		})).Return(user, nil).Once()

		res, err := uc.Register(ctx, newUser)

		assert.NoError(t, err)
		assert.Equal(t, user, res)
		repo.AssertExpectations(t)
	})

	t.Run("already exists", func(t *testing.T) {
		repo.On("CreateUser", ctx, mock.Anything).Return(nil, domain.ErrUserAlreadyExists).Once()

		res, err := uc.Register(ctx, newUser)

		assert.Error(t, err)
		assert.Nil(t, res)
		repo.AssertExpectations(t)
	})
}

func TestAuthUsecase_DummyLogin(t *testing.T) {
	uc := New(testCfg, zap.NewNop(), nil)
	ctx := context.Background()

	t.Run("admin success", func(t *testing.T) {
		token, err := uc.DummyLogin(ctx, domain.AdminType)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("user success", func(t *testing.T) {
		token, err := uc.DummyLogin(ctx, domain.UserType)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("invalid role", func(t *testing.T) {
		token, err := uc.DummyLogin(ctx, "invalid")
		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
		assert.Empty(t, token)
	})
}
