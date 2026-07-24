# ecommerce-api

Project 1 of the Backend Software Engineering Roadmap (2026) — built
module by module, each with its own doc in `docs/`. Go, `net/http`
(stdlib), PostgreSQL, no framework.

## What's here

| Layer | Package | Added in |
|---|---|---|
| Domain models | `internal/model` | 1.1 |
| Database + repositories | `internal/db`, `internal/repository` | 1.2 |
| Auth (bcrypt, JWT, middleware) | `internal/auth` | 1.3 |
| Business logic | `internal/service` | 1.3–1.5 |
| HTTP handlers | `internal/handler` | 1.3–1.5 |
| Entrypoint | `cmd/server` | 1.3+ |
| Schema migrations | `migrations/` | 1.2, 1.4 |

Read `docs/module-1.1.md` through `module-1.6.md` in order for the
reasoning behind each layer — they're written to be read alongside the
code, not instead of it.

## Running it

**Everything, via Docker:**
```
docker compose up -d
```
This builds the app image, starts Postgres, and runs the server on
`:8080`. **You still need to apply migrations once** before the app can
serve real requests — this compose stack doesn't run them automatically:
```
docker compose exec -T postgres psql -U ecommerce -d ecommerce < migrations/0001_init.up.sql
docker compose exec -T postgres psql -U ecommerce -d ecommerce < migrations/0002_idempotency_keys.up.sql
```

**Locally, without Docker for the app (Postgres still via Docker):**
```
docker compose up -d postgres
go mod tidy
export DATABASE_DSN="postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable"
export JWT_SECRET="local-dev-secret-do-not-use-in-production"
go run ./cmd/server
```

## Testing

Two tiers — see Module 1.2 and 1.4 docs for why they're kept separate:

```
go test ./...                                    # fast, no database
go test -tags=integration ./...                  # needs TEST_DATABASE_DSN set + migrations applied
```

## Trying the API end to end

```
curl -X POST localhost:8080/v1/register -d '{"email":"you@example.com","password":"password123"}'
curl -X POST localhost:8080/v1/login -d '{"email":"you@example.com","password":"password123"}'
# → {"token": "..."}

curl localhost:8080/v1/products
curl -X POST localhost:8080/v1/products \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Widget","price_cents":500,"stock":10}'

curl -X POST localhost:8080/v1/orders \
  -H "Authorization: Bearer <token>" \
  -H "Idempotency-Key: $(uuidgen)"
```

## Known, deliberate gaps (see individual module docs for why)

- No admin/RBAC — `POST /v1/products` only requires being logged in
  (closed properly in Project 4).
- Idempotency keys have no lease/expiry — a crashed in-flight request
  permanently blocks retries of that key (Module 1.4).
- No rate limiting on `/v1/login` yet (Project 3, revisited in Project 4).

## CI

`.github/workflows/ci.yml` runs `go vet`, `go build`, fast tests, applies
migrations against a real Postgres service container, then runs the
integration tests too — the whole test suite runs on every push, not
just the fast half.
