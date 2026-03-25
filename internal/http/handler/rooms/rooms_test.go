package rooms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type mockRoomsUsecase struct {
	mock.Mock
}

func (m *mockRoomsUsecase) CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (*domain.Room, error) {
	args := m.Called(ctx, newRoom)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}

func (m *mockRoomsUsecase) GetAllRooms(ctx context.Context) ([]domain.Room, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Room), args.Error(1)
}

func (m *mockRoomsUsecase) CreateScheduleRoom(ctx context.Context, newScheduler domain.CreateSchedule) (*domain.Schedule, error) {
	args := m.Called(ctx, newScheduler)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

func (m *mockRoomsUsecase) GetActiveRoomSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	return args.Get(0).([]domain.Slot), args.Error(1)
}

func TestRoomsHandler_RoomsList(t *testing.T) {
	uc := new(mockRoomsUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
		w := httptest.NewRecorder()

		rooms := []domain.Room{{ID: uuid.New(), Name: "Room 1"}}
		uc.On("GetAllRooms", mock.Anything).Return(rooms, nil).Once()

		h.RoomsList()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp ListRoomsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Len(t, resp.Rooms, 1)
		uc.AssertExpectations(t)
	})

	t.Run("internal error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
		w := httptest.NewRecorder()

		uc.On("GetAllRooms", mock.Anything).Return(nil, errors.New("db error")).Once()

		h.RoomsList()(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		uc.AssertExpectations(t)
	})
}

func TestRoomsHandler_RoomsCreate(t *testing.T) {
	uc := new(mockRoomsUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		reqBody, _ := json.Marshal(CreateRoomRequest{Name: "Room 1", Capacity: 10})
		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewReader(reqBody))

		// Add auth info to context
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		room := &domain.Room{ID: uuid.New(), Name: "Room 1", Capacity: 10}
		uc.On("CreateRoom", mock.Anything, mock.Anything).Return(room, nil).Once()

		h.RoomsCreate()(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		uc.AssertExpectations(t)
	})
}

func TestRoomsHandler_RoomsScheduleCreate(t *testing.T) {
	uc := new(mockRoomsUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		roomID := uuid.New()
		reqBody, _ := json.Marshal(Schedule{
			DaysOfWeek: []int16{1},
			StartTime:  "09:00",
			EndTime:    "18:00",
		})
		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(reqBody))

		// Add chi context
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("roomId", roomID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		// Add auth info
		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateScheduleRoom", mock.Anything, mock.Anything).Return(&domain.Schedule{ID: uuid.New(), RoomID: roomID}, nil).Once()

		h.RoomsScheduleCreate()(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("room not found", func(t *testing.T) {
		roomID := uuid.New()
		reqBody, _ := json.Marshal(Schedule{
			DaysOfWeek: []int16{1},
			StartTime:  "09:00",
			EndTime:    "18:00",
		})
		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(reqBody))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("roomId", roomID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		uc.On("CreateScheduleRoom", mock.Anything, mock.Anything).Return(nil, domain.ErrRoomNotFound).Once()

		h.RoomsScheduleCreate()(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		uc.AssertExpectations(t)
	})

	t.Run("invalid time", func(t *testing.T) {
		roomID := uuid.New()
		reqBody, _ := json.Marshal(Schedule{
			DaysOfWeek: []int16{1},
			StartTime:  "invalid",
			EndTime:    "18:00",
		})
		req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(reqBody))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("roomId", roomID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := domain.ContextWithAuth(req.Context(), domain.AuthInfo{UserID: uuid.New(), Role: domain.AdminType})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		h.RoomsScheduleCreate()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestRoomsHandler_RoomsSlotsList(t *testing.T) {
	uc := new(mockRoomsUsecase)
	h := New(zap.NewNop(), uc)

	t.Run("success", func(t *testing.T) {
		roomID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=2024-06-10", nil)

		// Add chi context
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("roomId", roomID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		w := httptest.NewRecorder()

		slots := []domain.Slot{{ID: uuid.New(), RoomID: roomID}}
		uc.On("GetActiveRoomSlots", mock.Anything, roomID, mock.Anything).Return(slots, nil).Once()

		h.RoomsSlotsList()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp ListSlotsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Len(t, resp.Slots, 1)
		uc.AssertExpectations(t)
	})

	t.Run("invalid date", func(t *testing.T) {
		roomID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=invalid", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("roomId", roomID.String())
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		w := httptest.NewRecorder()

		h.RoomsSlotsList()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
