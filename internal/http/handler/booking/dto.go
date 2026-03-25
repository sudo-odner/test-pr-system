package booking

type Booking struct {
	ID             string `json:"id"`
	SlotID         string `json:"slotId"`
	UserID         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

type CreateBookingRequest struct {
	SlotID               string `json:"slotId" validate:"required,uuid"`
	CreateConferenceLink bool   `json:"createConferenceLink,omitempty"`
}

type CreateBookingResponse struct {
	Booking Booking `json:"booking"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type ListBookingsResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}

type MyBookingsResponse struct {
	Bookings []Booking `json:"bookings"`
}

type CancelBookingResponse struct {
	Booking Booking `json:"booking"`
}
