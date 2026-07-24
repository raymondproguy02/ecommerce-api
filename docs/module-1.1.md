# Module 1.1 — Architecture & Domain Modeling

## Scope
This module only defines the domain — six structs in `internal/model`.
No database, no auth, no HTTP handlers yet. That's deliberate: get the
shape of the data right before writing anything that depends on it.

## Entities

| Entity | Purpose |
|---|---|
| `User` | A registered account. `PasswordHash` is tagged `json:"-"` so it can never be serialized into an API response — enforced at the type level, not by handler discipline. |
| `Product` | A catalog item. Price is `int64` cents, not `float64`, to avoid floating-point rounding on money. |
| `Cart` / `CartItem` | Mutable, in-progress selection. `CartItem` is the join table between `Cart` and `Product` — it exists because a cart↔product relationship is many-to-many and needs its own field (`Quantity`). |
| `Order` / `OrderItem` | Immutable snapshot taken at checkout. `OrderItem` duplicates `ProductID`, `Quantity`, and price *on purpose* — an order must reflect what the customer actually paid, even if the product's price changes later. |

## Key design decisions

1. **Cart vs. Order are separate tables, not one table with a status
   flag.** A cart is mutable; a placed order is not. Modeling them
   separately makes "orders are immutable" true by construction, not by
   convention.
2. **Money is `int64` cents.** `float64` arithmetic on money produces
   rounding errors that compound. This becomes non-negotiable by Project
   4 (Wallet API) — starting the habit here means it isn't a rewrite
   later.
3. **`OrderStatus` is a defined string type with constants, not a bare
   `string`.** Invalid statuses can't compile in, and callers get
   IDE autocomplete for valid values.
4. **No repository/service/handler yet.** Those depend on this model
   being settled first — see Module 1.2.

## Tests in this module

`internal/model/user_test.go` — verifies `PasswordHash` never appears in
JSON output. This is a regression guard: it fails loudly if someone later
removes the `json:"-"` tag or serializes the raw struct instead of a
response DTO.

Run: `go test ./internal/model/...`

## Corresponding video/slides
See `▶ MODULE 1.1` in `backend-2026-roadmap.md` (already generated).
