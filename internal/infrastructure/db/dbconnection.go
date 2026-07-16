package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Client struct {
	DB *sql.DB
}

func NewClientRepository(dsn string) (*Client, error) {
	if dsn == "" {
		return nil, fmt.Errorf("empty DSN provided")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &Client{
		DB: db,
	}, nil
}
