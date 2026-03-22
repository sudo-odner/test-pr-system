package postgres

import (
	"context"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateSchedules(ctx context.Context, newSchedules domain.CreateSchedules) (domain.Schedules, error) {
	const op = "repository.postgres.CreateSchedules"
	return domain.Schedules{}, nil
}

func (s *Storage) GetSchedulesByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedules, error) {
	const op = "repository.postgres.GetSchedulesByRoomID"
	return domain.Schedules{}, nil
}
