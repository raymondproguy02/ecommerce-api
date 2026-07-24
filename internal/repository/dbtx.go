package repository

import (
	"context"
	"database/sql"
)

// dbtx is satisfied by both *sql.DB and *sql.Tx. Every repository in this
// package is built against this interface instead of a concrete *sql.DB,
// specifically so Module 1.4's order-placement transaction can construct
// a repository bound to a single *sql.Tx and have every write inside
// PlaceOrder participate in the same all-or-nothing transaction — without
// any repository file needing to change to support it.
type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
