package model

import "time"

// Cart is the mutable, in-progress collection of items a user is building
// toward an order. It intentionally does NOT store price — price is looked
// up live from Product while the cart is still being edited, because a
// cart is not a commitment yet.
type Cart struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Items     []CartItem `json:"items"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// CartItem is the join between Cart and Product, carrying the one piece of
// data that relationship needs beyond the two IDs: how many.
type CartItem struct {
	ID        int `json:"id"`
	CartID    int `json:"cart_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}
