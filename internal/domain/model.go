package domain

import (
	"time"

	"github.com/google/uuid"
)

type RoleType string

const (
	AdminType RoleType = "admin"
	UserType  RoleType = "user"
)

type StatusType string

const (
	Active    StatusType = "active"
	Cancelled StatusType = "cancelled"
)

// User models
type User struct {
	ID        uuid.UUID
	Email     string
	Role      RoleType
	CreatedAt time.Time
}

type CreateUser struct {
	Email     string
	Password  string
	Role      RoleType
	CreatedAt time.Time
}

// Bookings models
type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         StatusType
	ConferenceLink string
	CreatedAt      time.Time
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
	StartTime  string
	EndTime    string
	CreatedAt  time.Time
}

type CreateSchedules struct {
	RoomID     uuid.UUID
	DaysOfWeek []int16
	StartTime  string
	EndTime    string
}

// Rooms models
type Room struct {
	ID          uuid.UUID
	Name        string
	Description string
	Capacity    int
	CreatedAt   time.Time
}

type CreateRoom struct {
	Name        string
	Description string
	Capacity    int
}

// Slots models
type Slot struct {
	ID       uuid.UUID
	RoomID   uuid.UUID
	StartAt  time.Time
	EndTime  time.Time
	IsBooked bool
}

type CreateSlot struct {
	RoomID  uuid.UUID
	StartAt time.Time
	EndTime time.Time
}
