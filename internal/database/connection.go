package database

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"
)

//go:embed migrations/001_create_cities.sql
var migrationSQL string

func Connect(databaseURL string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	if _, err := conn.Exec(context.Background(), migrationSQL); err != nil {
		conn.Close(context.Background())
		return nil, fmt.Errorf("running migration: %w", err)
	}

	return conn, nil
}