package model

import "time"

// Product is a catalog item. Price is stored in cents (int64) rather than
// a float, to avoid floating-point rounding errors on money — a decision
// that matters more once Project 4's wallet math depends on the same
// habit.
type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}
