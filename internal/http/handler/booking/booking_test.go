package booking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

	t.Run("forbidden - role not user", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.AdminType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		userID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader([]byte("invalid")))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation failed", func(t *testing.T) {
		userID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: ""})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid UUID", func(t *testing.T) {
		userID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: "invalid-uuid"})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("slot already booked", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateBooking", mock.Anything, slotID, userID, false).Return(nil, domain.ErrSlotAlreadyBooked).Once()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("slot not found", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateBooking", mock.Anything, slotID, userID, false).Return(nil, domain.ErrSlotNotFound).Once()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("slot in past", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateBooking", mock.Anything, slotID, userID, false).Return(nil, domain.ErrSlotInPast).Once()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("internal error", func(t *testing.T) {
		userID := uuid.New()
		slotID := uuid.New()
		reqBody, _ := json.Marshal(CreateBookingRequest{SlotID: slotID.String()})
		req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(reqBody))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateBooking", mock.Anything, slotID, userID, false).Return(nil, errors.New("internal")).Once()

		h.BookingsCreate()(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		uc.AssertExpectations(t)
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

	t.Run("unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
		w := httptest.NewRecorder()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("forbidden - role not admin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("invalid page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=invalid", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid pageSize", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list?pageSize=invalid", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("GetAllBookings", mock.Anything, 1, 20).Return(nil, nil, errors.New("internal")).Once()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("invalid parameters from usecase", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("GetAllBookings", mock.Anything, 1, 20).Return(nil, nil, domain.ErrInvalidParameters).Once()

		h.BookingsList()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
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

	t.Run("unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
		w := httptest.NewRecorder()

		h.BookingsMy()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("forbidden - role not user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsMy()(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		userID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("GetActiveUserBooking", mock.Anything, userID).Return([]domain.Booking{}, errors.New("internal")).Once()

		h.BookingsMy()(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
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

	t.Run("unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/bookings/id/cancel", nil)
		w := httptest.NewRecorder()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("forbidden - role not user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/bookings/id/cancel", nil)
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("invalid UUID", func(t *testing.T) {
		userID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/invalid/cancel", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("bookingId", "invalid")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("booking not found", func(t *testing.T) {
		userID := uuid.New()
		bookingID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("bookingId", bookingID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("CancelBooking", mock.Anything, userID, bookingID).Return(nil, domain.ErrBookingNotFound).Once()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("no access", func(t *testing.T) {
		userID := uuid.New()
		bookingID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("bookingId", bookingID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("CancelBooking", mock.Anything, userID, bookingID).Return(nil, domain.ErrNoAccess).Once()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("internal error", func(t *testing.T) {
		userID := uuid.New()
		bookingID := uuid.New()
		req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("bookingId", bookingID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: userID, Role: domain.UserType})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		uc.On("CancelBooking", mock.Anything, userID, bookingID).Return(nil, errors.New("internal")).Once()

		h.BookingsIDCancel()(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		uc.AssertExpectations(t)
	})
}
