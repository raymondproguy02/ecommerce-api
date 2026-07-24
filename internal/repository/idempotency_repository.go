package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// StoredResponse is what gets returned to a retried request instead of
// reprocessing it — the exact status and body the original request
// produced.
type StoredResponse struct {
	StatusCode int
	Body       []byte
}

// IdempotencyRepository is intentionally two operations, not a generic
// key-value store: Reserve happens before doing the real work, Complete
// happens after — the caller's control flow makes the "reserve, do work,
// complete" sequence explicit rather than hiding it behind a single
// "SaveIfAbsent" call.
type IdempotencyRepository interface {
	// Reserve attempts to claim a key for this request.
	//   reserved=true, existing=nil          → nobody's used this key yet; proceed.
	//   reserved=false, existing=non-nil      → this exact request already completed; replay it.
	//   reserved=false, existing=nil          → this key is currently being processed by
	//                                            another in-flight request; caller should
	//                                            reject with "try again shortly" rather than
	//                                            proceed (see Module 1.4 docs for why this
	//                                            case exists and its known limitation).
	Reserve(ctx context.Context, key string, userID int) (existing *StoredResponse, reserved bool, err error)
	Complete(ctx context.Context, key string, statusCode int, body []byte) error
}

type postgresIdempotencyRepository struct {
	db dbtx
}

func NewPostgresIdempotencyRepository(db dbtx) IdempotencyRepository {
	return &postgresIdempotencyRepository{db: db}
}

func (r *postgresIdempotencyRepository) Reserve(ctx context.Context, key string, userID int) (*StoredResponse, bool, error) {
	const insertQ = `INSERT INTO idempotency_keys (key, user_id) VALUES ($1, $2)`

	_, err := r.db.ExecContext(ctx, insertQ, key, userID)
	if err == nil {
		return nil, true, nil
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" { // 23505 = unique_violation
		return nil, false, fmt.Errorf("reserving idempotency key: %w", err)
	}

	// Unique violation: this key was already inserted by an earlier
	// request. Find out whether that request finished.
	const selectQ = `SELECT response_status, response_body FROM idempotency_keys WHERE key = $1`
	var status sql.NullInt32
	var body []byte
	if err := r.db.QueryRowContext(ctx, selectQ, key).Scan(&status, &body); err != nil {
		return nil, false, fmt.Errorf("fetching existing idempotency key: %w", err)
	}

	if !status.Valid {
		// Row exists but response_status is still NULL — the original
		// request hasn't completed yet. Known limitation: this has no
		// expiry/lease, so a request that crashed mid-processing without
		// ever calling Complete would leave this key permanently stuck.
		// A production system would add a lease timestamp and let a new
		// request take over after it expires — flagged here, not solved,
		// to keep this module's scope to the core pattern.
		return nil, false, nil
	}

	return &StoredResponse{StatusCode: int(status.Int32), Body: body}, false, nil
}

func (r *postgresIdempotencyRepository) Complete(ctx context.Context, key string, statusCode int, body []byte) error {
	const q = `UPDATE idempotency_keys SET response_status = $1, response_body = $2 WHERE key = $3`

	if _, err := r.db.ExecContext(ctx, q, statusCode, body, key); err != nil {
		return fmt.Errorf("completing idempotency key: %w", err)
	}
	return nil
}
