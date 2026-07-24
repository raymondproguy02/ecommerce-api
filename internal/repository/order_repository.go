package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ecommerce-api/internal/model"
)

// OrderRepository. Note: this module does NOT implement "place an order
// from a cart" — that operation has to decrement stock and create the
// order atomically, which is a database transaction spanning two
// repositories (Product and Order). That coordination belongs to the
// *service* layer and lands in Module 1.4. This module only gives Order
// its own storage primitives, the same way Module 1.2 did for every
// other entity.
type OrderRepository interface {
	Create(ctx context.Context, o model.Order) (model.Order, error)
	GetByID(ctx context.Context, id int) (model.Order, error)
	GetAllForUser(ctx context.Context, userID int) ([]model.Order, error)
}

// dbtx lives in dbtx.go — shared by every repository in this package so
// each can be constructed with either the plain connection pool or a
// transaction.
type postgresOrderRepository struct {
	db dbtx
}

// NewPostgresOrderRepository accepts dbtx rather than *sql.DB directly,
// so the same constructor works whether called with a plain connection
// pool or a transaction started by the service layer in Module 1.4.
func NewPostgresOrderRepository(db dbtx) OrderRepository {
	return &postgresOrderRepository{db: db}
}

func (r *postgresOrderRepository) Create(ctx context.Context, o model.Order) (model.Order, error) {
	const orderQ = `
		INSERT INTO orders (user_id, status, total_cents)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, orderQ, o.UserID, o.Status, o.TotalCents).
		Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return model.Order{}, fmt.Errorf("creating order: %w", err)
	}

	const itemQ = `
		INSERT INTO order_items (order_id, product_id, quantity, unit_price_cents)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	for i, item := range o.Items {
		if err := r.db.QueryRowContext(ctx, itemQ, o.ID, item.ProductID, item.Quantity, item.UnitPriceCents).
			Scan(&o.Items[i].ID); err != nil {
			return model.Order{}, fmt.Errorf("creating order item: %w", err)
		}
		o.Items[i].OrderID = o.ID
	}

	return o, nil
}

func (r *postgresOrderRepository) GetByID(ctx context.Context, id int) (model.Order, error) {
	var o model.Order
	const orderQ = `
		SELECT id, user_id, status, total_cents, created_at
		FROM orders WHERE id = $1`

	err := r.db.QueryRowContext(ctx, orderQ, id).
		Scan(&o.ID, &o.UserID, &o.Status, &o.TotalCents, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	if err != nil {
		return model.Order{}, fmt.Errorf("getting order: %w", err)
	}

	const itemsQ = `
		SELECT id, order_id, product_id, quantity, unit_price_cents
		FROM order_items WHERE order_id = $1`
	rows, err := r.db.QueryContext(ctx, itemsQ, id)
	if err != nil {
		return model.Order{}, fmt.Errorf("getting order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.UnitPriceCents); err != nil {
			return model.Order{}, fmt.Errorf("scanning order item: %w", err)
		}
		o.Items = append(o.Items, item)
	}
	if err := rows.Err(); err != nil {
		return model.Order{}, fmt.Errorf("iterating order items: %w", err)
	}

	return o, nil
}

func (r *postgresOrderRepository) GetAllForUser(ctx context.Context, userID int) ([]model.Order, error) {
	const q = `
		SELECT id, user_id, status, total_cents, created_at
		FROM orders WHERE user_id = $1 ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("listing orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalCents, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating orders: %w", err)
	}
	return orders, nil
}
