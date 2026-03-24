package booking

type Booking struct {
	ID             string `json:"id"`
	SlotID         string `json:"slotId"`
	UserID         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink"`
	CreatedAt      string `json:"createdAt"`
}

type BookingsCreateReq struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type BookingsCreateResp struct {
	Booking Booking `json:"booking"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type BookingsListResp struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}

type bookingsMyResp struct {
	Bookings []Booking `json:"bookings"`
}

type bookingsIDCancelResp struct {
	Booking Booking `json:"booking"`
}
