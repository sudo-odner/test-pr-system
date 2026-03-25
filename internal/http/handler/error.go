package handler

import (
	"net/http"

	"github.com/go-chi/render"
)

type ErrorCode string

const (
	CodeInvalidRequest    ErrorCode = "INVALID_REQUEST"
	CodeNotFound          ErrorCode = "NOT_FOUND"
	CodeRoomNotFound      ErrorCode = "ROOM_NOT_FOUND"
	CodeSlotNotFound      ErrorCode = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked ErrorCode = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound   ErrorCode = "BOOKING_NOT_FOUND"
	CodeForbidden         ErrorCode = "FORBIDDEN"
	CodeScheduleExists    ErrorCode = "SCHEDULE_EXISTS"
	CodeInternalError     ErrorCode = "INTERNAL_ERROR"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func RenderError(w http.ResponseWriter, r *http.Request, status int, errCode ErrorCode, message string) {
	render.Status(r, status)
	render.JSON(w, r, ErrorResponse{
		Error: ErrorDetail{
			Code:    errCode,
			Message: message,
		},
	})
}

type ErrorDetailInternal struct {
	Code    ErrorCode `json:"code" example:"INTERNAL_ERROR"`
	Message string    `json:"message" example:"internal server error"`
}

type InternalErrorResponse struct {
	Error ErrorDetailInternal `json:"error"`
}
