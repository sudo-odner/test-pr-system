package room

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (*domain.Room, error)
	GetAllRooms(ctx context.Context) ([]domain.Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error)

	CreateSchedule(ctx context.Context, s domain.CreateSchedule) (*domain.Schedule, error)
	GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)

	GetFreeSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
	CreateSlotsBatch(ctx context.Context, newSlots []domain.CreateSlot) ([]domain.Slot, error)
}

type RoomUsecase struct {
	log     *zap.Logger
	roomR   RoomRepository
	sfGroup singleflight.Group
}

func New(log *zap.Logger, roomR RoomRepository) *RoomUsecase {
	return &RoomUsecase{
		log:   log,
		roomR: roomR,
	}
}

func (u *RoomUsecase) CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (*domain.Room, error) {
	const op = "usecase.room.CreateRoom"

	room, err := u.roomR.CreateRoom(ctx, newRoom)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return room, nil
}

func (u *RoomUsecase) GetAllRooms(ctx context.Context) ([]domain.Room, error) {
	const op = "usecase.room.GetAllRooms"

	rooms, err := u.roomR.GetAllRooms(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rooms, nil
}

func (u *RoomUsecase) CreateScheduleRoom(ctx context.Context, newScheduler domain.CreateSchedule) (*domain.Schedule, error) {
	const op = "usecase.room.CreateScheduleRoom"

	schedule, err := u.roomR.CreateSchedule(ctx, newScheduler)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return schedule, nil
}

func (u *RoomUsecase) GetActiveRoomSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	const op = "usecase.room.GetActiveRoomSlots"

	schedule, err := u.roomR.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		return []domain.Slot{}, nil
	}

	dayOfWeek := int16(date.Weekday())
	if dayOfWeek == 0 {
		dayOfWeek = 7
	}

	if !slices.Contains(schedule.DaysOfWeek, dayOfWeek) {
		return []domain.Slot{}, nil
	}

	slots, err := u.roomR.GetFreeSlots(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(slots) == 0 {
		slots, err = u.singleGenSlots(ctx, roomID, date, schedule)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return slots, nil
}

func (u *RoomUsecase) singleGenSlots(ctx context.Context, roomID uuid.UUID, date time.Time, schedule *domain.Schedule) ([]domain.Slot, error) {
	sfKey := fmt.Sprintf("gen_slots_%s_%s", roomID.String(), date.Format("2006-01-02"))

	val, err, _ := u.sfGroup.Do(sfKey, func() (interface{}, error) {
		freeSlots, err := u.roomR.GetFreeSlots(ctx, roomID, date)
		if err != nil {
			return nil, err
		}
		if len(freeSlots) > 0 {
			return freeSlots, nil
		}

		newSlots := u.generateSlots(roomID, date, schedule.StartTime, schedule.EndTime)
		if len(newSlots) == 0 {
			return []domain.Slot{}, nil
		}

		_, err = u.roomR.CreateSlotsBatch(ctx, newSlots)
		if err != nil {
			u.log.Debug("failed save generated slots", zap.Error(err))
		}

		return u.roomR.GetFreeSlots(ctx, roomID, date)
	})

	if err != nil {
		return nil, err
	}

	return val.([]domain.Slot), nil
}

func (u *RoomUsecase) generateSlots(roomID uuid.UUID, date time.Time, start, end time.Time) []domain.CreateSlot {
	var slots []domain.CreateSlot

	current := time.Date(date.Year(), date.Month(), date.Day(), start.Hour(), start.Minute(), 0, 0, time.UTC)
	endTime := time.Date(date.Year(), date.Month(), date.Day(), end.Hour(), end.Minute(), 0, 0, time.UTC)

	for current.Add(30*time.Minute).Before(endTime) || current.Add(30*time.Minute).Equal(endTime) {
		slots = append(slots, domain.CreateSlot{
			RoomID:  roomID,
			StartAt: current,
			EndAt:   current.Add(30 * time.Minute),
		})
		current = current.Add(30 * time.Minute)
	}

	return slots
}
