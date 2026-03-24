package booking

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type BookingRepository interface {
	// Bookings
	CreateBooking(ctx context.Context, newBooking domain.CreateBooking) (*domain.Booking, error)
	UpdateBookingStatus(ctx context.Context, id uuid.UUID, status domain.StatusType) (*domain.Booking, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	GetActiveBookingByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	GetAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, *domain.BookingPagination, error)

	// Slots
	GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
}

type ConferenceService interface {
	CreateLink(ctx context.Context, slotID uuid.UUID) (string, error)
}

type BookingUsecase struct {
	log      *zap.Logger
	bookingR BookingRepository
}

func New(log *zap.Logger, bookingR BookingRepository, confService ConferenceService) *BookingUsecase {
	return &BookingUsecase{
		log:      log,
		bookingR: bookingR,
	}
}

func (u *BookingUsecase) CreateBooking(ctx context.Context, slotID, userID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	const op = "usecase.booking.CreateBooking"

	slot, err := u.bookingR.GetSlotByID(ctx, slotID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if slot.StartAt.Before(time.Now().UTC()) {
		return nil, fmt.Errorf("%s: slot is in the past: %w", op, domain.ErrSlotInPast)
	}

	var confLink string
	// TODO: Write service get conferenceLink
	confLink = "no used"

	booking, err := u.bookingR.CreateBooking(ctx, domain.CreateBooking{
		SlotID:         slotID,
		UserID:         userID,
		ConferenceLink: confLink,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return booking, nil
}

func (u *BookingUsecase) CancelBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.Booking, error) {
	const op = "usecase.booking.CancelBooking"

	booking, err := u.bookingR.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if booking.UserID != userID {
		return nil, fmt.Errorf("%s: %w", op, domain.ErrNoAccess)
	}

	if booking.Status == domain.Cancelled {
		return booking, nil
	}

	updatedBooking, err := u.bookingR.UpdateBookingStatus(ctx, bookingID, domain.Cancelled)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedBooking, nil
}

func (u *BookingUsecase) GetActiveUserBooking(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	const op = "usecase.booking.GetMyBookings"

	bookings, err := u.bookingR.GetActiveBookingByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, nil
}

func (u *BookingUsecase) GetAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, *domain.BookingPagination, error) {
	const op = "usecase.booking.GetAllBookings"

	if page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, nil, domain.ErrInvalidParameters
	}

	bookings, pagination, err := u.bookingR.GetAllBookings(ctx, page, pageSize)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, pagination, nil
}
