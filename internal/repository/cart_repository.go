package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ecommerce-api/internal/model"
)

// CartRepository manages a user's in-progress cart and its line items
// together, since a Cart without its Items is rarely useful on its own.
type CartRepository interface {
	GetOrCreateForUser(ctx context.Context, userID int) (model.Cart, error)
	AddItem(ctx context.Context, cartID, productID, quantity int) error
	RemoveItem(ctx context.Context, cartID, productID int) error
	GetWithItems(ctx context.Context, cartID int) (model.Cart, error)
	// ClearItems empties a cart after its contents have become an order.
	// Called from inside Module 1.4's order-placement transaction, via a
	// repository constructed with that transaction — see dbtx.go.
	ClearItems(ctx context.Context, cartID int) error
}

type postgresCartRepository struct {
	db dbtx
}

func NewPostgresCartRepository(db dbtx) CartRepository {
	return &postgresCartRepository{db: db}
}

// GetOrCreateForUser reflects a real product decision, not just a data
// shape: a user should always have exactly one active cart, created
// lazily on first use rather than at signup.
func (r *postgresCartRepository) GetOrCreateForUser(ctx context.Context, userID int) (model.Cart, error) {
	var c model.Cart

	const selectQ = `SELECT id, user_id, created_at, updated_at FROM carts WHERE user_id = $1`
	err := r.db.QueryRowContext(ctx, selectQ, userID).
		Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return model.Cart{}, fmt.Errorf("looking up cart: %w", err)
	}

	const insertQ = `
		INSERT INTO carts (user_id) VALUES ($1)
		RETURNING id, user_id, created_at, updated_at`
	err = r.db.QueryRowContext(ctx, insertQ, userID).
		Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return model.Cart{}, fmt.Errorf("creating cart: %w", err)
	}
	return c, nil
}

// AddItem upserts: adding a product already in the cart increases its
// quantity instead of creating a duplicate row — enforced by the
// UNIQUE(cart_id, product_id) constraint from the migration plus
// ON CONFLICT here, not by application-level checking.
func (r *postgresCartRepository) AddItem(ctx context.Context, cartID, productID, quantity int) error {
	const q = `
		INSERT INTO cart_items (cart_id, product_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity`

	if _, err := r.db.ExecContext(ctx, q, cartID, productID, quantity); err != nil {
		return fmt.Errorf("adding cart item: %w", err)
	}
	return nil
}

func (r *postgresCartRepository) RemoveItem(ctx context.Context, cartID, productID int) error {
	const q = `DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`

	res, err := r.db.ExecContext(ctx, q, cartID, productID)
	if err != nil {
		return fmt.Errorf("removing cart item: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking remove result: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresCartRepository) GetWithItems(ctx context.Context, cartID int) (model.Cart, error) {
	var c model.Cart
	const cartQ = `SELECT id, user_id, created_at, updated_at FROM carts WHERE id = $1`
	err := r.db.QueryRowContext(ctx, cartQ, cartID).
		Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Cart{}, ErrNotFound
	}
	if err != nil {
		return model.Cart{}, fmt.Errorf("getting cart: %w", err)
	}

	const itemsQ = `SELECT id, cart_id, product_id, quantity FROM cart_items WHERE cart_id = $1`
	rows, err := r.db.QueryContext(ctx, itemsQ, cartID)
	if err != nil {
		return model.Cart{}, fmt.Errorf("getting cart items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.CartItem
		if err := rows.Scan(&item.ID, &item.CartID, &item.ProductID, &item.Quantity); err != nil {
			return model.Cart{}, fmt.Errorf("scanning cart item: %w", err)
		}
		c.Items = append(c.Items, item)
	}
	if err := rows.Err(); err != nil {
		return model.Cart{}, fmt.Errorf("iterating cart items: %w", err)
	}

	return c, nil
}

func (r *postgresCartRepository) ClearItems(ctx context.Context, cartID int) error {
	const q = `DELETE FROM cart_items WHERE cart_id = $1`

	if _, err := r.db.ExecContext(ctx, q, cartID); err != nil {
		return fmt.Errorf("clearing cart: %w", err)
	}
	return nil
}
