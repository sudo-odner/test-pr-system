package domain

import (
	"time"

	"github.com/google/uuid"
)

type roleType string

var (
	AdminType roleType
	UserType  roleType
)

type statusType string

var (
	Active    = "active"
	Cancelled = "cencelled"
)

// User models
type User struct {
	ID       uuid.UUID
	Email    string
	Role     roleType
	CreateAt time.Time
}

type CreateUser struct {
	Email    string
	Passowrd string
	Role     roleType
	CreateAt time.Time
}

// Bookings models
type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         statusType
	ConferenceLink string
	CreateAt       time.Time
}

type CreateBooking struct {
	SlotID         uuid.UUID
	UserID         uuid.UUID
	ConferenceLink string
}

// Schedules models
type Schedules struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int16
	StartTime  time.Time
	EndTime    time.Time
	CreateAt   time.Time
}

type CreateSchedules struct {
	RoomID     uuid.UUID
	DaysOfWeek []int16
	StartTime  time.Time
	EndTime    time.Time
}

// Rooms models
type Room struct {
	ID          uuid.UUID
	Name        string
	Description string
	Capacity    int
	CreateAt    time.Time
}

type CreateRoom struct {
	Name        string
	Description string
	Capacity    int
}

// Slots models
type Slot struct {
	ID      uuid.UUID
	RoomID  uuid.UUID
	StartAt time.Time
	EndTime time.Time
}

type CreateSlot struct {
	RoomID  uuid.UUID
	StartAt time.Time
	EndTime time.Time
}
