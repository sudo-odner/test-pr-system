package auth

import (
	"context"
	"fmt"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/hash"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/lib/jwt"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, newUser domain.CreateUser) (user *domain.User, err error)
	GetUserByEmailWithPassword(ctx context.Context, email string) (*domain.User, string, error)
}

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

func (u *AuthUsecase) Login(ctx context.Context, email, password string) (token string, err error) {
	const op = "usecase.auth.Login"

	user, passwordHash, err := u.authR.GetUserByEmailWithPassword(ctx, email)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if !hash.Compare(password, passwordHash) {
		return "", fmt.Errorf("%s: %w", op, domain.ErrInvalidCredentials)
	}

	token, _, err = jwt.GenerateToken(u.cfgToken, user.ID, user.Role)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (u *AuthUsecase) Register(ctx context.Context, newUser domain.CreateUser) (user *domain.User, err error) {
	const op = "usecase.auth.Register"

	passwordHash, err := hash.Hash(newUser.Password)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err = u.authR.CreateUser(ctx, domain.CreateUser{
		Email:    newUser.Email,
		Password: passwordHash,
		Role:     newUser.Role,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (u *AuthUsecase) DummyLogin(ctx context.Context, role domain.RoleType) (token string, err error) {
	const op = "usecase.auth.DummyLogin"

	var id uuid.UUID
	switch role {
	case domain.AdminType:
		id = domain.DummyAdminUUID
	case domain.UserType:
		id = domain.DummyUserUUID
	default:
		return "", domain.ErrInvalidCredentials
	}

	token, _, err = jwt.GenerateToken(u.cfgToken, id, role)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return token, nil
}
