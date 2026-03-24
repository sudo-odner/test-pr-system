package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	fmt.Println(1, newUser)
	err = tx.QueryRow(ctx, `
		INSERT INTO users(id, email, password_hash, role)
		VALUES($1, $2, $3, $4)
		RETURNING created_at;
	`, userID, newUser.Email, newUser.Password, string(newUser.Role)).Scan(&returnCreateAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.User{
		ID:        userID,
		Email:     newUser.Email,
		Role:      newUser.Role,
		CreatedAt: returnCreateAt,
	}, nil
}

func (s *Storage) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const op = "repository.postgres.GetUserByID"

	user := domain.User{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, role, created_at FROM users
		WHERE id = $1;
	`, id).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const op = "repository.postgres.GetUserByEmail"

	user := domain.User{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, role, created_at FROM users
		WHERE email = $1;
	`, email).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

func (s *Storage) GetPasswordByID(ctx context.Context, id uuid.UUID) (string, error) {
	const op = "repository.postgres.GetPasswordByID"

	var passwordHash string
	err := s.pool.QueryRow(ctx, `
		SELECT password_hash FROM users
		WHERE id = $1;
	`, id).Scan(&passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrUserNotFound
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return passwordHash, nil
}

func (s *Storage) GetUserByEmailWithPassword(ctx context.Context, email string) (*domain.User, string, error) {
	const op = "repository.postgres.GetUserByEmailWithPassword"

	user := domain.User{}
	var hash string
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, role, password_hash, created_at FROM users
		WHERE email = $1;
	`, email).Scan(&user.ID, &user.Email, &user.Role, &hash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", domain.ErrUserNotFound
		}
		return nil, "", fmt.Errorf("%s: %w", op, err)
	}

	return &user, hash, nil
}
