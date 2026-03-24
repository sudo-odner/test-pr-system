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

func (s *Storage) CreateBooking(ctx context.Context, newBooking domain.CreateBooking) (booking *domain.Booking, err error) {
	const op = "repository.postgres.CreateBooking"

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

	bookingID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("%s: failed uuid.NewV7: %w", op, err)
	}

	var returnCreatedAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings(id, slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at;
	`, bookingID, newBooking.SlotID, newBooking.UserID, domain.Active, newBooking.ConferenceLink).Scan(&returnCreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrSlotAlreadyBooked
			}
			if pgErr.Code == "23503" {
				return nil, domain.ErrSlotNotFound
			}
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.Booking{
		ID:             bookingID,
		SlotID:         newBooking.SlotID,
		UserID:         newBooking.UserID,
		Status:         domain.Active,
		ConferenceLink: newBooking.ConferenceLink,
		CreatedAt:      returnCreatedAt,
	}, nil
}

func (s *Storage) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	const op = "repository.postgres.GetBookingByID"

	var booking domain.Booking
	err := s.pool.QueryRow(ctx, `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`, id).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrBookingNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &booking, nil
}

func (s *Storage) GetAllBookings(ctx context.Context, page, pageSize int) (bookings []domain.Booking, pagination *domain.BookingPagination, err error) {
	const op = "repository.postgres.GetAllBookings"

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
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

	var total int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}

	limit := pageSize
	offset := (page - 1) * pageSize
	rows, err := tx.Query(ctx, `
		SELECT id, slot_id, user_id, status, conference_link, created_at FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	bookings = make([]domain.Booking, 0)
	for rows.Next() {
		var booking domain.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", op, err)
		}

		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, &domain.BookingPagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Storage) GetActiveBookingByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	const op = "repository.postgres.GetActiveBookingByUserID"

	rows, err := s.pool.Query(ctx, `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1
			AND b.status = $2
			AND s.start_at >= NOW()
		ORDER BY s.start_at ASC;
	`, userID, domain.Active)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, nil
}

func (s *Storage) UpdateBookingStatus(ctx context.Context, id uuid.UUID, status domain.StatusType) (*domain.Booking, error) {
	const op = "repository.postgres.UpdateBookingStatus"

	var booking domain.Booking
	err := s.pool.QueryRow(ctx, `
		UPDATE bookings
		SET status = $1
		WHERE id = $2
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`, status, id).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrBookingNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &booking, nil
}
