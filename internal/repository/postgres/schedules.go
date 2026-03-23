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

func (s *Storage) CreateSchedules(ctx context.Context, newSchedules domain.CreateSchedules) (schedules *domain.Schedules, err error) {
	const op = "repository.postgres.CreateSchedules"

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

	schedulesID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("%s: failed uuid.NewV7: %w", op, err)
	}

	var returnCreatedAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO schedules(id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at;
	`, schedulesID, newSchedules.RoomID, newSchedules.DaysOfWeek, newSchedules.StartTime, newSchedules.EndTime).Scan(&returnCreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrScheduleAlreadyExists
			}
			if pgErr.Code == "23503" {
				return nil, domain.ErrRoomNotFound
			}
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.Schedules{
		ID:         schedulesID,
		RoomID:     newSchedules.RoomID,
		DaysOfWeek: newSchedules.DaysOfWeek,
		StartTime:  newSchedules.StartTime,
		EndTime:    newSchedules.EndTime,
		CreatedAt:  returnCreatedAt,
	}, nil
}

func (s *Storage) GetSchedulesByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedules, error) {
	const op = "repository.postgres.GetSchedulesByRoomID"

	var schedules domain.Schedules
	err := s.pool.QueryRow(ctx, `
		SELECT id, room_id, days_of_week, start_time, end_time, created_at FROM schedules
		WHERE room_id = $1
	`, roomID).Scan(&schedules.ID, &schedules.RoomID, &schedules.DaysOfWeek, &schedules.StartTime, &schedules.EndTime, &schedules.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrRoomNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &schedules, nil
}
