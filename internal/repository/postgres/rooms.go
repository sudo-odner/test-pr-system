package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (user *domain.Room, err error) {
	const op = "repository.postgres.CreateRoom"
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

	roomID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("%s: failed uuid.NewV7: %w", op, err)
	}

	var returnCreateAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO rooms(id, name, description, capacity, create_at)
		VALUES($1, $2, $3, $4, CURRENT_TIMESTAMP)
		RETURNING created_at;
	`, newRoom.Name, newRoom.Description, newRoom.Capacity).Scan(&returnCreateAt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.Room{
		ID:          roomID,
		Name:        newRoom.Name,
		Description: newRoom.Description,
		Capacity:    newRoom.Capacity,
		CreatedAt:   returnCreateAt,
	}, nil
}

func (s *Storage) GetListRoom(ctx context.Context) (rooms []domain.Room, err error) {
	const op = "repository.postgres.GetListRoom"
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, desciption, capacity, create_at FROM rooms
		ORDER BY created_at DESC;
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	rooms = make([]domain.Room, 0)
	for rows.Next() {
		var room domain.Room
		err = rows.Scan(
			&room.ID,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		rooms = append(rooms, room)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, err)
	}

	return rooms, nil
}
