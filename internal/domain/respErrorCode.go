package domain

type RespErrorCode string

const (
	CodeInvalidRequest    respErrorCode = "INVALID_REQUEST"
	CodeUnauthorized      respErrorCode = "UNAUTHORIZED"
	CodeNotFound          respErrorCode = "NOT_FOUND"
	CodeRoomNotFound      respErrorCode = "ROOM_NOT_FOUND"
	CodeSlotNotFound      respErrorCode = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked respErrorCode = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound   respErrorCode = "BOOKING_NOT_FOUND"
	CodeForbidden         respErrorCode = "FORBIDDEN"
	CodeScheduleExists    respErrorCode = "SCHEDULE_EXISTS"
	CodeInternalError     respErrorCode = "INTERNAL_ERROR"
)
