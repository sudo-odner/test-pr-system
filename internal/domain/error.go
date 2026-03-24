package domain

import "errors"

var (
	// JWT errors
	ErrInvalidToken = errors.New("Invalid token")
	ErrTokenExpired = errors.New("Expired token")

	ErrNoAccess           = errors.New("No access")
	ErrInvalidRole        = errors.New("Invalid role")
	ErrIncorrectPassword  = errors.New("Incorrect password")
	ErrInvalidCredentials = errors.New("Invalid credentials")

	ErrInvalidParameters = errors.New("Invalid parameters")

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
