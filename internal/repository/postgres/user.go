package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateUser(ctx context.Context, newUser domain.CreateUser) (user *domain.User, err error) {
	const op = "repository.postgres.CreateUser"

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}

		if commitErr := tx.Commit(ctx); commitErr != nil {
			err = fmt.Errorf("%s: %w", op, commitErr)
		}
	}()

	userID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("%s: failed uuid.NewV7 %w", op, err)
	}

	var returnCreateAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO users(id, email, password_hash, role, create_at)
		VALUES($1, $2, $3, $4, CURRENT_TIMESTAMP())
		RETURNING create_at;
	`, userID, newUser.Email, newUser.Password, newUser.Role).Scan(&returnCreateAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.User{
		ID:        userID,
		Email:     newUser.Email,
		Role:      newUser.Role,
		CreatedAt: returnCreateAt,
	}, nil
}

func (s *Storage) GetUserByID(ctx context.Context, id uuid.UUID) (user *domain.User, err error) {
	const op = "repository.postgres.GetUserByID"
	usr := domain.User{}
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, role, create_at FROM users
		WHERE id = $1;
	`, id).Scan(&usr.ID, &usr.Email, &usr.Role, &usr.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &usr, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (user *domain.User, err error) {
	const op = "repository.postgres.GetUserByEmail"
	usr := domain.User{}
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, role, create_at FROM users
		WHERE email = $1;
	`, email).Scan(&usr.ID, &usr.Email, &usr.Role, &usr.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &usr, nil
}

func (s *Storage) GetPasswordByID(ctx context.Context, id uuid.UUID) (passwordHash string, err error) {
	const op = "repository.postgres.GetPasswordByID"

	var hash string
	err = s.pool.QueryRow(ctx, `
		SELECT password_hash FROM users
		WHERE id = $1;
	`, id).Scan(&hash)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return hash, nil
}
