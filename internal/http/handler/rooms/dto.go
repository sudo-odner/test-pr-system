package rooms

type Room struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
	CreatedAt   string `json:"createdAt"`
}

type RoomsListResp struct {
	Rooms []Room `json:"rooms"`
}

type RoomsCreateReq struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity" validate:"required,min=1"`
}

type RoomsCreateResp struct {
	Room Room `json:"room"`
}

type Schedule struct {
	ID         string  `json:"id"`
	RoomID     string  `json:"roomId"`
	DaysOfWeek []int16 `json:"daysOfWeek" validate:"required,dive,min=1,max=7"`
	StartTime  string  `json:"startTime" validate:"required,datetime=15:04"`
	EndTime    string  `json:"endTime" validate:"required,datetime=15:04"`
}

type RoomsScheduleCreateResp struct {
	Schedule Schedule `json:"schedule"`
}

type Slot struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type RoomsSlotsListResp struct {
	Slots []Slot `json:"slots"`
}
