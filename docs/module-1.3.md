# Module 1.3 — Authentication

## Scope
Adds registration, login, JWT issuance/verification, and route
protection. Every endpoint before this module was public; `GET /me` is
the first protected one, proving the middleware chain works end to end.

## New files

| File | Purpose |
|---|---|
| `internal/auth/password.go` | bcrypt hash/verify. No decrypt function exists — bcrypt isn't reversible by design. |
| `internal/auth/jwt.go` | `TokenIssuer` — issues and verifies short-lived JWTs. Secret and TTL are constructor params, not globals, so tests can use their own throwaway secret. |
| `internal/auth/middleware.go` | Wraps `http.Handler`, exactly like the logging/recovery middleware pattern from earlier conversations. Verifies the `Authorization: Bearer <token>` header, injects user ID into `context.Context`, or responds 401 and never calls the real handler. |
| `internal/service/user_service.go` | `Register` and `Login` — the only place that touches both the repository and the `auth` package. |
| `internal/handler/auth_handler.go` | `POST /register`, `POST /login`. |
| `internal/handler/me_handler.go` | `GET /me` — a minimal protected route, proof the middleware works. |
| `cmd/server/main.go` | First real entrypoint for this project — wires DB, token issuer, service, and handlers together. |

## Design decisions worth understanding

1. **Same error for "wrong password" and "email doesn't exist."**
   `Login` returns `ErrInvalidCredentials` in both cases. Distinguishing
   them in the response would let an attacker enumerate registered
   emails — a real, common vulnerability class, not a hypothetical one.
2. **JWT secret and TTL come from the constructor, not a package-level
   variable.** `main.go` refuses to start (`log.Fatal`) if `JWT_SECRET`
   isn't set — failing loudly at startup beats silently signing tokens
   with an empty secret.
3. **`context.WithValue` carries the user ID, nothing else.** The
   handler pulls it back out with `auth.UserIDFromContext`. This is
   `context.Context` doing exactly the job it's meant for — the
   *identity* established once by the middleware, available anywhere
   downstream in that request's call chain, without re-verifying the
   token in every handler.
4. **The JWT payload only holds `user_id`.** JWT payloads are
   base64-encoded, not encrypted — anyone holding the token can decode
   and read the payload. Nothing sensitive belongs in it.

## Tests in this module

- `internal/auth/auth_test.go` — hashing round-trips, token issue/verify,
  tampered-token rejection, cross-secret rejection, TTL validation.
- `internal/service/user_service_test.go` — against a `fakeUserRepository`
  (in-memory, same pattern as your bookstore practice app), so these run
  instantly with no database: registration validation, duplicate-email
  handling, login success/failure paths.

Run: `go test ./...` — none of this module's tests need Postgres running.

## What's still missing on purpose

`Login` issues a token but there's no refresh-token flow, no logout/
token-revocation, and no rate limiting on login attempts yet. Rate
limiting on auth endpoints specifically is a real gap worth naming — it's
picked up properly in Project 3's rate-limiting module and revisited with
higher stakes in Project 4. Not solving it here is a deliberate scope
boundary, not an oversight.

## Corresponding video/slides
See `▶ MODULE 1.3` in `backend-2026-roadmap.md`.
