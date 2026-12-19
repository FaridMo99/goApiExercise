package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrMissingField     = errors.New("missing field on the struct")
	ErrConnectionFailed = errors.New("connection to the database failed")
)

type DbClient struct {
	URL                    string
	Ctx                    context.Context
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetimeSeconds int
	PingTimeoutSeconds     int
}

func (dbc DbClient) Connect() (*sql.DB, error) {
	if dbc.URL == "" {
		return nil, fmt.Errorf("%w: URL", ErrMissingField)
	}

	ctx := dbc.Ctx
	if ctx == nil {
		ctx = context.Background()
	}

	maxOpen := dbc.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 25
	}
	maxIdle := dbc.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 25
	}
	lifetime := time.Duration(dbc.ConnMaxLifetimeSeconds) * time.Second
	if lifetime <= 0 {
		lifetime = 5 * time.Minute
	}
	pingTimeout := time.Duration(dbc.PingTimeoutSeconds) * time.Second
	if pingTimeout <= 0 {
		pingTimeout = 5 * time.Second
	}

	conn, err := sql.Open("pgx", dbc.URL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	conn.SetMaxOpenConns(maxOpen)
	conn.SetMaxIdleConns(maxIdle)
	conn.SetConnMaxLifetime(lifetime)

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := conn.PingContext(pingCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("%w: %w", ErrConnectionFailed, err)
	}

	return conn, nil
}
