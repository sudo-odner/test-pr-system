package room

import "go.uber.org/zap"

type RoomRepository interface{}

type RoomUsecase struct {
	log   *zap.Logger
	roomR RoomRepository
}

func New(log *zap.Logger, roomR RoomRepository) *RoomUsecase {
	return &RoomUsecase{
		log:   log,
		roomR: roomR,
	}
}
