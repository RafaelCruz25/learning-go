package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(coonString string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), coonString)
	if err != nil {
		log.Fatal(err)
	}
	return pool
}
