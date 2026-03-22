package postgres

import (
	"context"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateUser(ctx context.Context, u domain.CreateUser) (domain.User, error) {
	const op = "repository.postgres.CreateUser"
	return domain.User{}, nil
}

func (s *Storage) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const op = "repository.postgres.GetUserByID"
	return domain.User{}, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	const op = "repository.postgres.GetUserByEmail"
	return domain.User{}, nil
}

func (s *Storage) GetPasswordByID(ctx context.Context, id uuid.UUID) (string, error) {
	const op = "repository.postgres.GetPasswordByID"
	return "", nil
}
