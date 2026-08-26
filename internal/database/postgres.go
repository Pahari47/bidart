package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDb(dbUrl string) (*pgxpool.Pool, error) {
	return  pgxpool.New(context.Background(), dbUrl)
}