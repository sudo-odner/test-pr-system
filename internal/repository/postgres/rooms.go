package postgres

import (
	"context"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
)

func (s *Storage) CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (domain.Room, error) {
	const op = "repoository.psotgres.CreateRoom"
	return domain.Room{}, nil
}

func (s *Storage) GetListRoom(ctx context.Context) ([]domain.Room, error) {
	const op = "repoository.psotgres.GetListRoom"
	return nil, nil
}
