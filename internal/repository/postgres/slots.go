package postgres

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateSlotsBatch(ctx context.Context, newSlots []domain.CreateSlot) ([]domain.Slot, error) {
	const op = "repository.postgres.CreateSlotsBatch"
	return nil, nil
}

func (s *Storage) GetSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	const op = "repository.postgres.GetSlots"
	return nil, nil
}
