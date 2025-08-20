package db

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func ConnectDB(cfg *Config) (*pgx.Conn, error) {
	return pgx.Connect(context.Background(), cfg.DSN())
}
