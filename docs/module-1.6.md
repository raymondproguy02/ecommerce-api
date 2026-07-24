# Module 1.6 — Testing & Deployment

## Scope
Closes out Project 1: a table-driven test example, a Dockerfile, a
docker-compose stack that includes the app itself (not just Postgres),
and CI that runs both test tiers against a real Postgres service
container.

## New files

| File | Purpose |
|---|---|
| `Dockerfile` | Multi-stage build — Go toolchain and source stay in stage 1; the final image is just the compiled binary + CA certs. |
| `docker-compose.yml` (updated) | Now has an `app` service alongside `postgres`, with a healthcheck-gated `depends_on` so the app doesn't start racing an unready database. |
| `.github/workflows/ci.yml` | `go vet` → `go build` → fast tests → apply migrations → integration tests, all against a real Postgres service container in the CI runner. |
| `internal/service/table_driven_example_test.go` | The canonical table-driven test for this project. |
| `README.md` | Project-level entry point — how to run it, test it, and where each module's reasoning lives. |

## Design decisions worth understanding

1. **Multi-stage Dockerfile, not a single `FROM golang` image.** The
   build stage has the full Go toolchain, source, and module cache —
   none of which needs to exist in what actually runs in production. The
   final image only has the compiled static binary and CA certificates.
   Smaller image, smaller attack surface, faster deploys.

2. **`docker-compose`'s `app` service depends on Postgres's *healthcheck*,
   not just its container being started.** `depends_on: condition:
   service_healthy` waits for Postgres to actually accept connections —
   `condition: service_started` (the default) only waits for the
   container process to launch, which is not the same thing and is a
   classic source of "works when I run it slowly, fails in CI" bugs.

3. **CI runs a real Postgres service container, applies real migrations,
   and runs the integration tests — not just the fast ones.** A CI
   pipeline that only runs `go test ./...` would silently never execute
   `PlaceOrder`'s transaction logic, the single most important piece of
   correctness in this entire project. "Basic CI" here still means the
   whole test suite runs, every push — basic refers to the pipeline's
   simplicity (four sequential steps, no elaborate tooling), not to test
   coverage.

4. **The table-driven test in this module covers `Register`'s validation
   rules, not `PlaceOrder`.** Deliberately: table-driven tests fit pure,
   input-in/error-out validation logic well — one row per case, one loop.
   `PlaceOrder`'s tests (Module 1.4) stay as separate functions because
   each scenario needs meaningfully different setup (different stock
   levels, a second call with the same key) that doesn't compress well
   into one table's columns. Recognizing *when* the table-driven shape
   fits — and when it doesn't — is the actual skill; reaching for it
   automatically everywhere would make the `PlaceOrder` tests harder to
   read, not easier.

## Tests in this module

`internal/service/table_driven_example_test.go` —
`TestUserService_Register_Validation`, five cases (one valid, four
invalid) run through a single `t.Run` loop instead of five separate test
functions.

## Project 1: complete

Every module from 1.1 through 1.6 is now built: domain models, a real
Postgres-backed repository layer, JWT auth with route protection,
transactional and idempotent order placement, a polished/versioned API
surface, and a full test-and-deploy story. `README.md` is the map back
into all of it.

## Corresponding video/slides
See `▶ MODULE 1.6` in `backend-2026-roadmap.md`. That's the last script
for Project 1 — Project 2 (Real Estate) starts fresh at Module 2.1
whenever you're ready.
