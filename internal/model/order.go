package model

import "time"

// OrderStatus is a closed set of valid states — a defined type instead of
// a bare string, so invalid values can't compile in and callers get
// autocomplete instead of guessing spellings.
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order is an immutable snapshot taken at checkout time. Unlike Cart, it
// DOES store price on each line item (see OrderItem) — once placed, an
// order must reflect the price the customer actually agreed to, even if
// the product's price changes the next day.
type Order struct {
	ID         int         `json:"id"`
	UserID     int         `json:"user_id"`
	Status     OrderStatus `json:"status"`
	Items      []OrderItem `json:"items"`
	TotalCents int64       `json:"total_cents"`
	CreatedAt  time.Time   `json:"created_at"`
}

// OrderItem freezes product price and quantity at the moment of purchase.
// It deliberately duplicates data that also lives on Product — that
// duplication is the point, not an oversight.
type OrderItem struct {
	ID             int   `json:"id"`
	OrderID        int   `json:"order_id"`
	ProductID      int   `json:"product_id"`
	Quantity       int   `json:"quantity"`
	UnitPriceCents int64 `json:"unit_price_cents"`
}
