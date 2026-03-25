package room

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

type mockRoomRepo struct {
	mock.Mock
}

func (m *mockRoomRepo) CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (*domain.Room, error) {
	args := m.Called(ctx, newRoom)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}

func (m *mockRoomRepo) GetAllRooms(ctx context.Context) ([]domain.Room, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Room), args.Error(1)
}

func (m *mockRoomRepo) CreateSchedule(ctx context.Context, s domain.CreateSchedule) (*domain.Schedule, error) {
	args := m.Called(ctx, s)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

func (m *mockRoomRepo) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

func (m *mockRoomRepo) GetFreeSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	return args.Get(0).([]domain.Slot), args.Error(1)
}

func (m *mockRoomRepo) CreateSlotsBatch(ctx context.Context, newSlots []domain.CreateSlot) ([]domain.Slot, error) {
	args := m.Called(ctx, newSlots)
	return args.Get(0).([]domain.Slot), args.Error(1)
}

func TestRoomUsecase_GenerateSlots(t *testing.T) {
	uc := &RoomUsecase{}
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	start, _ := time.Parse("15:04", "09:00")
	end, _ := time.Parse("15:04", "10:30")

	slots := uc.generateSlots(roomID, date, start, end)

	assert.Len(t, slots, 3) // 09:00-09:30, 09:30-10:00, 10:00-10:30
	assert.Equal(t, "09:00", slots[0].StartAt.Format("15:04"))
	assert.Equal(t, "09:30", slots[0].EndAt.Format("15:04"))
	assert.Equal(t, "10:00", slots[2].StartAt.Format("15:04"))
	assert.Equal(t, "10:30", slots[2].EndAt.Format("15:04"))
}

func TestRoomUsecase_GetActiveRoomSlots(t *testing.T) {
	repo := new(mockRoomRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC) // Monday

	startTime, _ := time.Parse("15:04", "09:00")
	endTime, _ := time.Parse("15:04", "10:00")
	schedule := &domain.Schedule{
		RoomID:     roomID,
		DaysOfWeek: []int16{1}, // Monday
		StartTime:  startTime,
		EndTime:    endTime,
	}

	t.Run("success from db", func(t *testing.T) {
		repo.On("GetScheduleByRoomID", ctx, roomID).Return(schedule, nil).Once()
		dbSlots := []domain.Slot{{ID: uuid.New(), RoomID: roomID}}
		repo.On("GetFreeSlots", ctx, roomID, date).Return(dbSlots, nil).Once()

		res, err := uc.GetActiveRoomSlots(ctx, roomID, date)

		assert.NoError(t, err)
		assert.Equal(t, dbSlots, res)
		repo.AssertExpectations(t)
	})

	t.Run("generate slots", func(t *testing.T) {
		repo.On("GetScheduleByRoomID", ctx, roomID).Return(schedule, nil).Once()
		repo.On("GetFreeSlots", ctx, roomID, date).Return([]domain.Slot{}, nil).Once()

		// Inside singleGenSlots
		repo.On("GetFreeSlots", ctx, roomID, date).Return([]domain.Slot{}, nil).Once()
		repo.On("CreateSlotsBatch", ctx, mock.Anything).Return([]domain.Slot{}, nil).Once()
		genSlots := []domain.Slot{{ID: uuid.New(), RoomID: roomID}}
		repo.On("GetFreeSlots", ctx, roomID, date).Return(genSlots, nil).Once()

		res, err := uc.GetActiveRoomSlots(ctx, roomID, date)

		assert.NoError(t, err)
		assert.Equal(t, genSlots, res)
		repo.AssertExpectations(t)
	})

	t.Run("wrong day of week", func(t *testing.T) {
		repo.On("GetScheduleByRoomID", ctx, roomID).Return(schedule, nil).Once()
		tuesday := date.AddDate(0, 0, 1)

		res, err := uc.GetActiveRoomSlots(ctx, roomID, tuesday)

		assert.NoError(t, err)
		assert.Empty(t, res)
		repo.AssertExpectations(t)
	})
}

func TestRoomUsecase_CreateRoom(t *testing.T) {
	repo := new(mockRoomRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		newRoom := domain.CreateRoom{Name: "Room 1"}
		room := &domain.Room{ID: uuid.New(), Name: "Room 1"}
		repo.On("CreateRoom", ctx, newRoom).Return(room, nil).Once()

		res, err := uc.CreateRoom(ctx, newRoom)

		assert.NoError(t, err)
		assert.Equal(t, room, res)
		repo.AssertExpectations(t)
	})
}

func TestRoomUsecase_GetAllRooms(t *testing.T) {
	repo := new(mockRoomRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		rooms := []domain.Room{{ID: uuid.New(), Name: "Room 1"}}
		repo.On("GetAllRooms", ctx).Return(rooms, nil).Once()

		res, err := uc.GetAllRooms(ctx)

		assert.NoError(t, err)
		assert.Equal(t, rooms, res)
		repo.AssertExpectations(t)
	})
}

func TestRoomUsecase_CreateScheduleRoom(t *testing.T) {
	repo := new(mockRoomRepo)
	uc := New(zap.NewNop(), repo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		newSched := domain.CreateSchedule{RoomID: uuid.New()}
		sched := &domain.Schedule{ID: uuid.New()}
		repo.On("CreateSchedule", ctx, newSched).Return(sched, nil).Once()

		res, err := uc.CreateScheduleRoom(ctx, newSched)

		assert.NoError(t, err)
		assert.Equal(t, sched, res)
		repo.AssertExpectations(t)
	})
}
