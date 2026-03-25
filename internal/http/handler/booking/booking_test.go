package booking

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type mockBookingUsecase struct {
	mock.Mock
}

func (m *mockBookingUsecase) CreateBooking(ctx context.Context, slotID, userID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	args := m.Called(ctx, slotID, userID, createConferenceLink)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingUsecase) GetAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, *domain.BookingPagination, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]domain.Booking), args.Get(1).(*domain.BookingPagination), args.Error(2)
}

func (m *mockBookingUsecase) GetActiveUserBooking(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Booking), args.Error(1)
}

func (m *mockBookingUsecase) CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, userID, bookingID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func TestBookingHandler_BookingsCreate(t *testing.T) {
	uc := new(mockBookingUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		booking := &domain.Booking{ID: uuid.New(), SlotID: slotID, UserID: userID}
		uc.On("CreateBooking", mock.Anything, slotID, userID, false).Return(booking, nil).Once()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("unauthorized", func(t *testing.T) {
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: uuid.New().String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))
		w := httptest.NewRecorder()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestBookingHandler_BookingsList(t *testing.T) {
	uc := new(mockBookingUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=10", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		bookings := []domain.Booking{{ID: uuid.New()}}
		pagination := &domain.BookingPagination{Page: 1, PageSize: 10, Total: 1}
		uc.On("GetAllBookings", mock.Anything, 1, 10).Return(bookings, pagination, nil).Once()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		uc.AssertExpectations(t)
	})
}

func TestBookingHandler_BookingsMy(t *testing.T) {
	uc := new(mockBookingUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		userID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		bookings := []domain.Booking{{ID: uuid.New(), UserID: userID}}
		uc.On("GetActiveUserBooking", mock.Anything, userID).Return(bookings, nil).Once()

		h.BookingsMy()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		uc.AssertExpectations(t)
	})
}

func TestBookingHandler_BookingsIDCancel(t *testing.T) {
	uc := new(mockBookingUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		userID := uuid.New()
		bookingID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("bookingId", bookingID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		booking := &domain.Booking{ID: bookingID, UserID: userID, Status: domain.Cancelled}
		uc.On("CancelBooking", mock.Anything, userID, bookingID).Return(booking, nil).Once()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		uc.AssertExpectations(t)
	})
}
