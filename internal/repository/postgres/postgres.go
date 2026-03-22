package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type storage struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*storage, error) {
	const op = "repository.postgres.New"
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("%s: ping failed: %w", op, err)
	}

	return &storage{
		pool: pool,
	}, nil
}

func Close(ctx context.Context, storage *storage) {
	storage.pool.Close()
}
