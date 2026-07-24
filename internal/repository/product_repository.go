package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ecommerce-api/internal/model"
)

// ProductListParams controls GetPage. SortBy and SortDir are validated by
// the caller (see product_service.go) against a fixed whitelist before
// they ever reach this file — see the comment on GetPage for why that
// matters.
type ProductListParams struct {
	Limit        int
	Offset       int
	NameContains string
	SortBy       string // "id", "name", or "price" — already validated by the time it gets here
	SortDir      string // "asc" or "desc" — already validated by the time it gets here
}

// ProductRepository — same five-method shape as your bookstore practice
// app's BookRepository, plus GetPage for Module 1.5's pagination/
// filtering/sorting. The interface is the part that doesn't change when
// the implementation goes from an in-memory map to real SQL.
type ProductRepository interface {
	Create(ctx context.Context, p model.Product) (model.Product, error)
	GetByID(ctx context.Context, id int) (model.Product, error)
	GetAll(ctx context.Context) ([]model.Product, error)
	// GetPage returns one page of products plus the total row count
	// matching the filter (ignoring Limit/Offset) — the count a client
	// needs to know how many pages exist.
	GetPage(ctx context.Context, params ProductListParams) ([]model.Product, int, error)
	Update(ctx context.Context, id int, p model.Product) (model.Product, error)
	Delete(ctx context.Context, id int) error
	// DecrementStock atomically reduces stock by quantity, in a single SQL
	// statement — never "read stock, subtract in Go, write it back."
	// That read-then-write pattern is a race condition: two concurrent
	// orders could both read stock=1, both decide there's enough, and
	// both succeed, leaving stock at -1. Doing the check and the
	// subtraction in one WHERE-guarded UPDATE closes that gap entirely —
	// see Module 1.4's docs.
	DecrementStock(ctx context.Context, productID, quantity int) (model.Product, error)
}

type postgresProductRepository struct {
	db dbtx
}

func NewPostgresProductRepository(db dbtx) ProductRepository {
	return &postgresProductRepository{db: db}
}

func (r *postgresProductRepository) Create(ctx context.Context, p model.Product) (model.Product, error) {
	const q = `
		INSERT INTO products (name, description, price_cents, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, q, p.Name, p.Description, p.PriceCents, p.Stock).
		Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return model.Product{}, fmt.Errorf("creating product: %w", err)
	}
	return p, nil
}

func (r *postgresProductRepository) GetByID(ctx context.Context, id int) (model.Product, error) {
	const q = `
		SELECT id, name, description, price_cents, stock, created_at
		FROM products WHERE id = $1`

	var p model.Product
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.PriceCents, &p.Stock, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("getting product: %w", err)
	}
	return p, nil
}

// GetAll intentionally has no pagination yet — that's Module 1.5's job.
// Adding it here would be scope creep before the concept is introduced.
func (r *postgresProductRepository) GetAll(ctx context.Context) ([]model.Product, error) {
	const q = `
		SELECT id, name, description, price_cents, stock, created_at
		FROM products ORDER BY id`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("listing products: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.PriceCents, &p.Stock, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating products: %w", err)
	}
	return products, nil
}

// GetPage implements pagination, filtering, and sorting.
//
// SortBy and SortDir are inserted directly into the query string via
// fmt.Sprintf, NOT passed as $-parameters — and that's deliberate, not a
// lapse in the "always parameterize" rule from Module 1.2. Postgres
// doesn't allow column names or ORDER BY direction to be bound as query
// parameters at all; they have to be part of the SQL text. That's exactly
// why ProductListParams.SortBy/SortDir are validated against a fixed
// whitelist in the service layer *before* they ever reach this method —
// see product_service.go. Every actual VALUE in this query (the name
// filter, limit, offset) still goes through $-placeholders like normal.
func (r *postgresProductRepository) GetPage(ctx context.Context, p ProductListParams) ([]model.Product, int, error) {
	sortColumn := "id"
	switch p.SortBy {
	case "name":
		sortColumn = "name"
	case "price":
		sortColumn = "price_cents"
	}
	sortDir := "ASC"
	if p.SortDir == "desc" {
		sortDir = "DESC"
	}

	where := ""
	args := []any{}
	if p.NameContains != "" {
		where = "WHERE name ILIKE $1"
		args = append(args, "%"+p.NameContains+"%")
	}

	countQ := fmt.Sprintf("SELECT COUNT(*) FROM products %s", where)
	var total int
	if err := r.db.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting products: %w", err)
	}

	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	listQ := fmt.Sprintf(
		`SELECT id, name, description, price_cents, stock, created_at
		 FROM products %s
		 ORDER BY %s %s
		 LIMIT $%d OFFSET $%d`,
		where, sortColumn, sortDir, limitPos, offsetPos,
	)
	args = append(args, p.Limit, p.Offset)

	rows, err := r.db.QueryContext(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing products page: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var pr model.Product
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.Description, &pr.PriceCents, &pr.Stock, &pr.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scanning product: %w", err)
		}
		products = append(products, pr)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating products page: %w", err)
	}

	return products, total, nil
}

func (r *postgresProductRepository) Update(ctx context.Context, id int, p model.Product) (model.Product, error) {
	const q = `
		UPDATE products
		SET name = $1, description = $2, price_cents = $3, stock = $4
		WHERE id = $5
		RETURNING id, name, description, price_cents, stock, created_at`

	var updated model.Product
	err := r.db.QueryRowContext(ctx, q, p.Name, p.Description, p.PriceCents, p.Stock, id).
		Scan(&updated.ID, &updated.Name, &updated.Description, &updated.PriceCents, &updated.Stock, &updated.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("updating product: %w", err)
	}
	return updated, nil
}

func (r *postgresProductRepository) Delete(ctx context.Context, id int) error {
	const q = `DELETE FROM products WHERE id = $1`

	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("deleting product: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking delete result: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DecrementStock is one UPDATE, guarded by WHERE stock >= quantity, so the
// check-and-subtract happens atomically inside Postgres. If two requests
// race for the last unit, the database — not Go code — decides which one
// wins; the loser gets zero rows affected and ErrInsufficientStock, never
// a negative stock value. This is the "push it into the database" fix
// from the concurrency-safe-counters lesson, applied here because it's
// the one that fits best: durable, atomic, no extra moving parts.
func (r *postgresProductRepository) DecrementStock(ctx context.Context, productID, quantity int) (model.Product, error) {
	const q = `
		UPDATE products
		SET stock = stock - $1
		WHERE id = $2 AND stock >= $1
		RETURNING id, name, description, price_cents, stock, created_at`

	var p model.Product
	err := r.db.QueryRowContext(ctx, q, quantity, productID).
		Scan(&p.ID, &p.Name, &p.Description, &p.PriceCents, &p.Stock, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		// Zero rows could mean "product doesn't exist" or "not enough
		// stock" — the UPDATE's WHERE clause can't tell us which, so we
		// ask explicitly to return the right error to the caller.
		if _, getErr := r.GetByID(ctx, productID); errors.Is(getErr, ErrNotFound) {
			return model.Product{}, ErrNotFound
		}
		return model.Product{}, ErrInsufficientStock
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("decrementing stock: %w", err)
	}
	return p, nil
}
