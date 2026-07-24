# Module 1.2 — Database Layer

## Scope
Moves every entity from Module 1.1 off an in-memory map and onto real
Postgres, via `database/sql` + the `pgx` driver — no ORM. Still no auth
(1.3), no order-placement transaction (1.4).

## What's new here

- **`internal/db`** — connection pool setup with explicit
  `MaxOpenConns`/`MaxIdleConns`/`ConnMaxLifetime`, and a `Ping()` at
  startup so a bad connection string fails immediately, not on the first
  real request.
- **`migrations/0001_init.up.sql` / `.down.sql`** — one table per Module
  1.1 struct, plus `CHECK` constraints (`price_cents >= 0`,
  `quantity > 0`) enforcing at the database level what the Go structs
  imply but can't guarantee on their own.
- **`internal/repository`** — one file per aggregate (`user`, `product`,
  `cart`, `order`), each behind the same kind of interface your bookstore
  practice app used. The interface shape is unchanged; only what's behind
  it changed, from `map[int]T` to parameterized SQL.
- **Every method now takes `context.Context`.** This is genuinely new
  compared to earlier practice apps — a real database call can and should
  respect the caller's cancellation/deadline, so a client that gives up
  waiting doesn't leave an orphaned query running.

## Design decisions worth understanding, not just reading

1. **Parameterized queries only — `$1, $2`, never string concatenation.**
   This isn't a style preference; it's what prevents SQL injection.
2. **`ON CONFLICT ... DO UPDATE` for `CartItem.AddItem`.** Adding a
   product already in the cart increases quantity instead of creating a
   duplicate row. Enforced by the `UNIQUE(cart_id, product_id)`
   constraint plus this upsert — the database guarantees it, not
   application-level "check first" logic (which would itself be a race
   condition under concurrent requests).
3. **`OrderRepository` accepts a `dbtx` interface (satisfied by both
   `*sql.DB` and `*sql.Tx`), not a concrete `*sql.DB`.** This is
   deliberate setup for Module 1.4: placing an order needs to decrement
   stock and create the order atomically, inside one transaction. Because
   the repository only depends on the `dbtx` interface, Module 1.4's
   service layer can pass in a transaction instead of the plain
   connection pool, and none of this file has to change.
4. **`OrderRepository.Create` does not decrement product stock.** That
   coordination — "this is really two writes that must succeed or fail
   together" — belongs to the service layer, not the repository. Module
   1.2's job is giving each entity correct, isolated storage; Module 1.4
   is where they get composed.

## Tests in this module

Two tiers, deliberately separated:

- **Fast, no database:** Module 1.1's existing tests still run with
  plain `go test ./...` — nothing in this module touches those or
  requires a database to pass.
- **Integration tests:** `internal/repository/product_repository_
  integration_test.go`, behind the `integration` build tag, so they're
  excluded from a normal `go test ./...` run entirely. Run them with a
  real Postgres available:
  ```
  docker compose up -d
  # apply migrations/0001_init.up.sql against it
  TEST_DATABASE_DSN="postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable" \
    go test -tags=integration ./internal/repository/...
  ```

## To run this module locally

```
docker compose up -d
go mod tidy   # resolves the pgx dependency — required once, needs network access
```
Apply `migrations/0001_init.up.sql` with your migration tool of choice
(`goose`/`golang-migrate` — introduced by name in the roadmap script for
this module; either works, this repo doesn't hardcode one).

## Corresponding video/slides
See `▶ MODULE 1.2` in `backend-2026-roadmap.md`.
