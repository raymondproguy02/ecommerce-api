# Module 1.5 — API Design Polish

## Scope
Every endpoint gets versioned (`/v1/...`), every error response gets a
consistent, code-based shape, and — because polishing pagination needed
somewhere to apply it — this module also adds the `Product` HTTP surface
that didn't exist yet: `GET /v1/products` (paginated, filterable,
sortable), `GET /v1/products/{id}`, `POST /v1/products`.

## New/changed files

| File | Change |
|---|---|
| `internal/handler/response.go` (new) | `writeJSON`/`writeError` moved here from `auth_handler.go`, one shared place. `writeError` now takes a `code` alongside the message. |
| `internal/handler/auth_handler.go`, `me_handler.go`, `order_handler.go` | Routes now prefixed `/v1/`; every `writeError` call now passes a `Code*` constant. |
| `internal/repository/product_repository.go` | Added `ProductListParams` and `GetPage` — pagination + filter + sort. |
| `internal/service/product_service.go` (new) | `ListPage` — where query-param defaults and the sort-field whitelist live. |
| `internal/handler/product_handler.go` (new) | `GET /v1/products`, `GET /v1/products/{id}`, `POST /v1/products`. |

## Design decisions worth understanding

1. **Error shape: `{"error": {"code": "...", "message": "..."}}`,
   everywhere.** A client can now reliably `switch` on `error.code`
   instead of string-matching `error.message` — messages can change
   wording without breaking a client's error handling; codes are the
   actual contract. Every handler in this project uses the same
   `Code*` constants from `response.go`.

2. **Sort field/direction can't be parameterized — so they're
   whitelisted instead.** This is the one place in the project where
   user input goes directly into SQL text via `fmt.Sprintf` rather than
   a `$1` placeholder, because Postgres doesn't allow binding column
   names or `ASC`/`DESC` as query parameters at all — they have to be
   part of the literal SQL. The fix isn't "don't do this," it's "never
   let unvalidated input reach that `Sprintf` call": `ProductService.
   ListPage` maps any `SortBy` not in a fixed allow-list (`id`, `name`,
   `price`) to a safe default *before* it reaches the repository. The
   repository trusts the value only because the service already
   checked it — that trust boundary is the actual security control here,
   not the SQL syntax itself.
   `TestProductService_ListPage_RejectsUnknownSortField` sends
   `"id; DROP TABLE products;--"` as a sort field specifically to prove
   this boundary holds.

3. **`?limit=` has a hard ceiling (100), even though nothing asked for
   one.** An unbounded limit is a self-inflicted way to let one request
   pull an entire table — this is a small, easy-to-miss detail that
   belongs in the same "polish" bucket as pagination itself.

4. **A malformed `?page=abc` doesn't 400 the request.** It's treated the
   same as omitting the param — falls back to the default. Being strict
   about the *shape* of a request body (Module 1.1–1.4's validation) is
   different from being strict about *optional* query params meant to
   have sane fallbacks; conflating the two makes an API needlessly
   fragile.

5. **`POST /v1/products` is authenticated but not role-restricted.**
   Anyone with an account can create a product right now. That's a real
   gap, named explicitly in the code and here — not fixed properly until
   Project 4's RBAC module gives you an actual `admin` role to check
   against instead of a placeholder.

## Tests in this module

`internal/service/product_service_test.go` — fake-repository unit tests
covering: default page/limit/sort values, the 100-item limit ceiling,
correct offset math from `page`, and — the important one — that an
unrecognized sort field never reaches the repository unchanged.

Run: `go test ./...`

## Corresponding video/slides
See `▶ MODULE 1.5` in `backend-2026-roadmap.md`.
