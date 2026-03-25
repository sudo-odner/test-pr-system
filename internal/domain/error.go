package domain

import "errors"

var (
	// JWT errors
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("expired token")

	ErrNoAccess           = errors.New("no access")
	ErrInvalidRole        = errors.New("invalid role")
	ErrIncorrectPassword  = errors.New("incorrect password")
	ErrInvalidCredentials = errors.New("invalid credentials")

	ErrInvalidParameters = errors.New("invalid parameters")

	ErrSlotInPast = errors.New("slot in past")

	// User errors
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")

	// Room errors
	ErrRoomNotFound = errors.New("room not found")

	// Schedule errors
	ErrScheduleAlreadyExists = errors.New("schedule for this room already exists")

	// Slot errors
	ErrSlotNotFound      = errors.New("slot not found")
	ErrSlotAlreadyBooked = errors.New("slot is already booked")

	// Booking errors
	ErrBookingNotFound = errors.New("booking not found")
)
