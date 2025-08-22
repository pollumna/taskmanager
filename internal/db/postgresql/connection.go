package postgresql

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(cfg *Config) (*pgxpool.Pool, error) {
	return pgxpool.New(context.Background(), cfg.DSN())
}
