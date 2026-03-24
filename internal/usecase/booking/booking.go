package booking

import "go.uber.org/zap"

type BookingRepository interface{}

type AuthUsecase struct {
	log      *zap.Logger
	bookingR BookingRepository
}

func New(log *zap.Logger, bookingR BookingRepository) *AuthUsecase {
	return &AuthUsecase{
		log:      log,
		bookingR: bookingR,
	}
}
