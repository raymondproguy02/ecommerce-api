-- 0002_idempotency_keys.up.sql
-- Supports Module 1.4: one row per Idempotency-Key header seen on
-- POST /orders. The UNIQUE constraint on `key` is what makes the
-- "insert, and treat a conflict as 'already seen'" pattern in
-- IdempotencyRepository.Reserve atomic — Postgres itself rejects the
-- second concurrent insert of the same key, so there's no race between
-- "check if it exists" and "insert it."

CREATE TABLE idempotency_keys (
    id              SERIAL PRIMARY KEY,
    key             TEXT NOT NULL UNIQUE,
    user_id         INTEGER NOT NULL REFERENCES users(id),
    response_status INTEGER,      -- NULL while the original request is still being processed
    response_body   JSONB,        -- NULL until the original request completes
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_idempotency_keys_key ON idempotency_keys(key);
