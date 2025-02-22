package postgres

import (
	"github.com/jackc/pgx/v4/pgxpool"
	"golang.org/x/net/context"
)

type RewardStorage struct {
	pool *pgxpool.Pool
}

func NewRewardStorage(dsn string) (*RewardStorage, error) {
	pool, err := pgxpool.Connect(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	storage := &RewardStorage{
		pool: pool,
	}

	return storage, nil
}
