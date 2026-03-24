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

func (s *Storage) CreateSlotsBatch(ctx context.Context, newSlots []domain.CreateSlot) (slots []domain.Slot, err error) {
	const op = "repository.postgres.CreateSlotsBatch"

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

	slots = make([]domain.Slot, 0, len(newSlots))
	rows := make([][]any, 0, len(newSlots))
	for _, ns := range newSlots {
		slotID, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("%s: failed uuid.NewV7: %w", op, err)
		}
		slots = append(slots, domain.Slot{
			ID:       slotID,
			RoomID:   ns.RoomID,
			StartAt:  ns.StartAt,
			EndAt:    ns.EndAt,
			IsBooked: false,
		})
		rows = append(rows, []any{slotID, ns.RoomID, ns.StartAt, ns.EndAt})
	}

	_, err = tx.CopyFrom(
		ctx,
		pgx.Identifier{"slots"},
		[]string{"id", "room_id", "start_at", "end_at"},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, domain.ErrRoomNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return slots, nil
}

func (s *Storage) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	const op = "repository.postgres.GetSlotByID"

	var slot domain.Slot
	err := s.pool.QueryRow(ctx, `
		SELECT id, room_id, start_at, end_at FROM slots
		WHERE id = $1;
	`, id).Scan(&slot.ID, &slot.RoomID, &slot.StartAt, &slot.EndAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSlotNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &slot, nil
}

func (s *Storage) GetFreeSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	const op = "repository.postgres.GetFreeSlots"

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.room_id, s.start_at, s.end_at FROM slots s
		WHERE s.room_id = $1
			AND s.start_at >= $2
			AND s.start_at < $3
			AND NOT EXISTS (
				SELECT 1 FROM bookings b
				WHERE b.slot_id = s.id AND b.status = $4
			)
		ORDER BY s.start_at ASC;
	`, roomID, startOfDay, endOfDay, domain.Active)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var slots []domain.Slot
	for rows.Next() {
		var slot domain.Slot
		err = rows.Scan(
			&slot.ID,
			&slot.RoomID,
			&slot.StartAt,
			&slot.EndAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		slot.IsBooked = false
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return slots, nil
}
