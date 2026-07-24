// Package db owns connecting to Postgres and configuring the connection
// pool. Nothing here knows about products, users, or orders — that's the
// repository package's job.
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
)

// Config holds everything needed to open and tune a connection pool.
// Pool limits are explicit fields, not left at sql.DB's defaults — the
// defaults are effectively unbounded, which is fine locally and a real
// production risk under load.
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DefaultConfig returns sane starting points for local development.
// Production values should come from environment/config, not this file.
func DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
	}
}

// Connect opens a pool and verifies it's actually reachable before
// returning — failing fast at startup beats failing on the first request.
func Connect(cfg Config) (*sql.DB, error) {
	conn, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	conn.SetMaxOpenConns(cfg.MaxOpenConns)
	conn.SetMaxIdleConns(cfg.MaxIdleConns)
	conn.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("pinging db: %w", err)
	}

	return conn, nil
}
