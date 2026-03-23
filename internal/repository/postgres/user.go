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

	row := tx.QueryRow(ctx, `
		INSERT INTO users(email, password_hash, role, create_at)
		VALUES($1, $2, $3, CURRENT_TIMESTAMP())
		RETURNING id, create_at;
	`, newUser.Email, newUser.Password, newUser.Role)

	var returnID uuid.UUID
	var returnCreateAt time.Time
	if err = row.Scan(&returnID, &returnCreateAt); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.User{
		ID:        returnID,
		Email:     newUser.Email,
		Role:      newUser.Role,
		CreatedAt: returnCreateAt,
	}, nil
}

func (s *Storage) GetUserByID(ctx context.Context, id uuid.UUID) (user *domain.User, err error) {
	const op = "repository.postgres.GetUserByID"
	user = &domain.User{}
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, role, create_at FROM users
		WHERE id = $1;
	`, id).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (user *domain.User, err error) {
	const op = "repository.postgres.GetUserByEmail"
	user = &domain.User{}
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, role, create_at FROM users
		WHERE email = $1;
	`, email).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (s *Storage) GetPasswordByID(ctx context.Context, id uuid.UUID) (password string, err error) {
	const op = "repository.postgres.GetPasswordByID"
	err = s.pool.QueryRow(ctx, `
		SELECT password_hash FROM users
		WHERE id = $1;
	`, id).Scan(&password)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return password, nil
}
