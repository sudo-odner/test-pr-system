package booking

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type mockBookingRepo struct {
	mock.Mock
}

func (m *mockBookingRepo) CreateBooking(ctx context.Context, newBooking domain.CreateBooking) (*domain.Booking, error) {
	args := m.Called(ctx, newBooking)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) UpdateBookingStatus(ctx context.Context, id uuid.UUID, status domain.StatusType) (*domain.Booking, error) {
	args := m.Called(ctx, id, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) GetActiveBookingByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) GetAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, *domain.BookingPagination, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]domain.Booking), args.Get(1).(*domain.BookingPagination), args.Error(2)
}

func (m *mockBookingRepo) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Slot), args.Error(1)
}

func TestBookingUsecase_CreateBooking(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		slotID := uuid.New()
		slot := &domain.Slot{
			ID:      slotID,
			StartAt: time.Now().Add(time.Hour).UTC(),
		}
		booking := &domain.Booking{
			ID:     uuid.New(),
			SlotID: slotID,
			UserID: userID,
			Status: domain.Active,
		}

		repo.On("GetSlotByID", ctx, slotID).Return(slot, nil).Once()
		repo.On("CreateBooking", ctx, mock.Anything).Return(booking, nil).Once()

		res, err := uc.CreateBooking(ctx, slotID, userID, false)

		assert.NoError(t, err)
		assert.Equal(t, booking, res)
		repo.AssertExpectations(t)
	})

	t.Run("slot in past", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		slotID := uuid.New()
		pastSlot := &domain.Slot{
			ID:      slotID,
			StartAt: time.Now().Add(-time.Hour).UTC(),
		}
		repo.On("GetSlotByID", ctx, slotID).Return(pastSlot, nil).Once()

		res, err := uc.CreateBooking(ctx, slotID, userID, false)

		assert.ErrorIs(t, err, domain.ErrSlotInPast)
		assert.Nil(t, res)
		repo.AssertExpectations(t)
	})

	t.Run("slot already booked", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		slotID := uuid.New()
		slot := &domain.Slot{
			ID:      slotID,
			StartAt: time.Now().Add(time.Hour).UTC(),
		}
		repo.On("GetSlotByID", ctx, slotID).Return(slot, nil).Once()
		repo.On("CreateBooking", ctx, mock.Anything).Return(nil, domain.ErrSlotAlreadyBooked).Once()

		res, err := uc.CreateBooking(ctx, slotID, userID, false)

		assert.ErrorIs(t, err, domain.ErrSlotAlreadyBooked)
		assert.Nil(t, res)
		repo.AssertExpectations(t)
	})
}

func TestBookingUsecase_CancelBooking(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		bookingID := uuid.New()
		booking := &domain.Booking{
			ID:     bookingID,
			UserID: userID,
			Status: domain.Active,
		}

		repo.On("GetBookingByID", ctx, bookingID).Return(booking, nil).Once()
		repo.On("UpdateBookingStatus", ctx, bookingID, domain.Cancelled).Return(&domain.Booking{Status: domain.Cancelled}, nil).Once()

		res, err := uc.CancelBooking(ctx, userID, bookingID)

		assert.NoError(t, err)
		assert.Equal(t, domain.Cancelled, res.Status)
		repo.AssertExpectations(t)
	})

	t.Run("not owner", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		bookingID := uuid.New()
		booking := &domain.Booking{
			ID:     bookingID,
			UserID: userID,
			Status: domain.Active,
		}

		repo.On("GetBookingByID", ctx, bookingID).Return(booking, nil).Once()

		res, err := uc.CancelBooking(ctx, uuid.New(), bookingID)

		assert.ErrorIs(t, err, domain.ErrNoAccess)
		assert.Nil(t, res)
		repo.AssertExpectations(t)
	})

	t.Run("already cancelled", func(t *testing.T) {
		repo := new(mockBookingRepo)
		uc := New(zap.NewNop(), repo)
		userID := uuid.New()
		bookingID := uuid.New()
		cancelled := &domain.Booking{ID: bookingID, UserID: userID, Status: domain.Cancelled}
		repo.On("GetBookingByID", ctx, bookingID).Return(cancelled, nil).Once()

		res, err := uc.CancelBooking(ctx, userID, bookingID)

		assert.NoError(t, err)
		assert.Equal(t, domain.Cancelled, res.Status)
		repo.AssertExpectations(t)
	})
}

func TestBookingUsecase_GetActiveUserBooking(t *testing.T) {
	repo := new(mockBookingRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		bookings := []domain.Booking{{ID: uuid.New()}}
		repo.On("GetActiveBookingByUserID", ctx, userID).Return(bookings, nil).Once()

		res, err := uc.GetActiveUserBooking(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, bookings, res)
		repo.AssertExpectations(t)
	})
}

func TestBookingUsecase_GetAllBookings(t *testing.T) {
	repo := new(mockBookingRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		bookings := []domain.Booking{{ID: uuid.New()}}
		pagination := &domain.BookingPagination{Total: 1}
		repo.On("GetAllBookings", ctx, 1, 10).Return(bookings, pagination, nil).Once()

		res, pg, err := uc.GetAllBookings(ctx, 1, 10)

		assert.NoError(t, err)
		assert.Equal(t, bookings, res)
		assert.Equal(t, pagination, pg)
		repo.AssertExpectations(t)
	})

	t.Run("invalid params", func(t *testing.T) {
		res, pg, err := uc.GetAllBookings(ctx, 0, 10)
		assert.ErrorIs(t, err, domain.ErrInvalidParameters)
		assert.Nil(t, res)
		assert.Nil(t, pg)
	})
}
