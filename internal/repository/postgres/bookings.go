package postgres

import (
	"context"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
)

func (s *Storage) CreateBooking(ctx context.Context, b domain.CreateBooking) (domain.Booking, error) {
	const op = "repository.postgres.CreateBooking"
	return domain.Booking{}, nil
}

func (s *Storage) GetAllBooking(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	const op = "repository.postgres.GetAllBooking"
	return []domain.Booking{domain.Booking{}}, 0, nil
}

func (s *Storage) GetBookingByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	const op = "repository.postgres.GetBookingByUserID"
	return []domain.Booking{domain.Booking{}}, nil
}

func (s *Storage) CancelBookingByID(ctx context.Context, id uuid.UUID) error {
	const op = "repository.postgres.CancelBookingByID"
	return nil
}
