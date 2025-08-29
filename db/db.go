package db

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// postgres://postgres:3344@localhost:5432/bunker_dev
func NewPostgresConn(url string) (*pgx.Conn, error) {
	db, err := pgx.Connect(context.Background(), url)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(context.Background()); err != nil {
		return nil, err
	}

	return db, nil
}
