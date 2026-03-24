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
	Email    string
	Password string
	Role     RoleType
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

type BookingPagination struct {
	Page     int
	PageSize int
	Total    int
}

// Schedules models
type Schedules struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int16
	StartTime  time.Time
	EndTime    time.Time
	CreatedAt  time.Time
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
	EndAt    time.Time
	IsBooked bool
}

type CreateSlot struct {
	RoomID  uuid.UUID
	StartAt time.Time
	EndAt   time.Time
}
