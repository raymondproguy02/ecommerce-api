# Module 1.4 — Orders, Transactions & Idempotency

## Scope
The first module where a single operation touches three tables and must
succeed or fail as one unit: placing an order reads the cart, decrements
stock, and creates the order — atomically — and is safe to retry without
double-charging inventory.

## New files

| File | Purpose |
|---|---|
| `internal/repository/dbtx.go` | The shared interface (`ExecContext`/`QueryContext`/`QueryRowContext`) satisfied by both `*sql.DB` and `*sql.Tx`. Every repository now depends on this, not a concrete `*sql.DB` — set up back in 1.2, used for real here. |
| `internal/repository/idempotency_repository.go` | `Reserve`/`Complete` — the insert-first, unique-constraint-catches-duplicates pattern. |
| `migrations/0002_idempotency_keys.up/down.sql` | The table backing it. |
| `internal/service/order_service.go` | `PlaceOrder`, `GetOrder`, `ListOrders`. |
| `internal/handler/order_handler.go` | `POST /orders`, `GET /orders`, `GET /orders/{id}`. |
| `ProductRepository.DecrementStock` (added to `product_repository.go`) | Atomic, single-statement stock decrement. |
| `CartRepository.ClearItems` (added to `cart_repository.go`) | Empties a cart after checkout. |

## Design decisions worth understanding

1. **Stock decrement is one SQL statement, not read-then-subtract-then-write.**
   `UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1`.
   If two requests race for the last unit, Postgres's row lock decides
   who wins — the loser gets zero rows affected, mapped to
   `ErrInsufficientStock`. Reading stock into Go, subtracting, then
   writing it back would let both requests read the same starting value
   and both "succeed," leaving stock negative. This is the same lesson
   as the concurrency-safe-counters concept, applied here because
   correctness matters more than anywhere else it'll show up before
   Project 3.

2. **Idempotency is insert-first, not check-then-insert.**
   `Reserve` attempts an `INSERT` immediately. If another request already
   inserted that key, Postgres's `UNIQUE` constraint rejects the second
   insert with error code `23505`, and *that* rejection is what tells us
   the key was already used — not a separate `SELECT` beforehand. A
   check-then-insert (`SELECT ... ; if not found, INSERT`) has a race
   condition of its own: two concurrent requests with the same key could
   both pass the check before either inserts. Catching the constraint
   violation sidesteps that entirely.

3. **Known limitation, stated plainly: an in-flight key with no lease.**
   If a request reserves a key and then crashes before calling
   `Complete`, that key is stuck — `response_status` stays `NULL`
   forever, and every retry gets `ErrIdempotencyKeyInFlight`. A
   production system would add a lease timestamp and let a new request
   take over after it expires. Not implemented here — flagged in the
   code and in this doc — because the core pattern (reserve → do work →
   complete) is the module's teaching point, and a lease adds real
   complexity without changing that core lesson.

4. **`OrderService.PlaceOrder` builds repositories on the fly, from a
   transaction, inside the method.** `UserService` (Module 1.3) instead
   held pre-built repository instances — the difference is deliberate.
   `PlaceOrder` is the one place in this project where the *service*, not
   the repository, needs to control transaction boundaries, because it's
   coordinating three repositories that all need to see the same
   uncommitted writes.

5. **`GetOrder` returns the same `ErrNotFound` whether the order doesn't
   exist or belongs to someone else.** A user probing order IDs
   shouldn't be able to distinguish "wrong ID" from "someone else's real
   order exists" — same reasoning as Module 1.3's identical-error choice
   for login.

## Tests in this module

Unlike Module 1.3, `PlaceOrder` is tested via **integration test only**
(`internal/service/order_service_integration_test.go`, `-tags=integration`),
not a fake-repository unit test. This is a deliberate, stated tradeoff:
`PlaceOrder`'s entire responsibility is coordinating a real database
transaction, and a fake repository can't meaningfully simulate
transaction semantics (rollback-on-error, one connection shared across
three repository calls) without essentially reimplementing a database.
Testing it against real Postgres is testing the actual thing it does.

Three scenarios covered:
- Happy path: stock decrements correctly, order total is correct, cart
  is cleared.
- Insufficient stock: the whole transaction rolls back — stock is
  provably *unchanged*, not partially decremented.
- Idempotent retry: calling `PlaceOrder` twice with the same key
  decrements stock exactly once and returns the same order both times.

```
docker compose up -d
# apply migrations/0001_init.up.sql and 0002_idempotency_keys.up.sql
TEST_DATABASE_DSN="postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable" \
  go test -tags=integration ./internal/service/...
```

## Corresponding video/slides
See `▶ MODULE 1.4` in `backend-2026-roadmap.md`.
