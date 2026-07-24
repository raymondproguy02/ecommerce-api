package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

var (
	ErrEmptyCart              = errors.New("cart is empty")
	ErrIdempotencyKeyRequired = errors.New("idempotency key is required")
	ErrIdempotencyKeyInFlight = errors.New("a request with this idempotency key is already being processed")
)

// OrderService coordinates Cart, Product, and Order — the thing none of
// those repositories can do on their own, because "place an order" is
// really three operations (read cart, decrement stock, create order)
// that must all succeed or all fail together.
//
// Unlike UserService, this service holds *sql.DB directly instead of
// pre-built repository instances. That's deliberate: PlaceOrder needs to
// open one transaction and build every repository it touches on top of
// that same transaction, not the plain connection pool. Reads that don't
// need transactional consistency (GetOrder, ListOrders) use plain,
// non-transactional repositories instead.
type OrderService struct {
	db          *sql.DB
	orderReader repository.OrderRepository
}

func NewOrderService(db *sql.DB, orderReader repository.OrderRepository) *OrderService {
	return &OrderService{db: db, orderReader: orderReader}
}

// PlaceOrder converts a user's cart into an order. idempotencyKey must be
// supplied by the caller — the handler rejects its absence before this is
// ever called. See Module 1.4 docs for why it's a hard requirement on
// this endpoint specifically.
func (s *OrderService) PlaceOrder(ctx context.Context, userID int, idempotencyKey string) (model.Order, error) {
	if idempotencyKey == "" {
		return model.Order{}, ErrIdempotencyKeyRequired
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Order{}, fmt.Errorf("beginning transaction: %w", err)
	}
	// Rollback is a no-op if Commit already succeeded — this defer is
	// the safety net for every early return below, including ones we
	// haven't thought to add yet.
	defer tx.Rollback()

	idemRepo := repository.NewPostgresIdempotencyRepository(tx)
	existing, reserved, err := idemRepo.Reserve(ctx, idempotencyKey, userID)
	if err != nil {
		return model.Order{}, fmt.Errorf("reserving idempotency key: %w", err)
	}
	if !reserved {
		if existing == nil {
			return model.Order{}, ErrIdempotencyKeyInFlight
		}
		var replay model.Order
		if err := json.Unmarshal(existing.Body, &replay); err != nil {
			return model.Order{}, fmt.Errorf("decoding stored order: %w", err)
		}
		return replay, nil // retry of a completed request — no new writes at all
	}

	cartRepo := repository.NewPostgresCartRepository(tx)
	cart, err := cartRepo.GetOrCreateForUser(ctx, userID)
	if err != nil {
		return model.Order{}, fmt.Errorf("loading cart: %w", err)
	}
	cart, err = cartRepo.GetWithItems(ctx, cart.ID)
	if err != nil {
		return model.Order{}, fmt.Errorf("loading cart items: %w", err)
	}
	if len(cart.Items) == 0 {
		return model.Order{}, ErrEmptyCart
	}

	productRepo := repository.NewPostgresProductRepository(tx)

	var orderItems []model.OrderItem
	var totalCents int64
	for _, item := range cart.Items {
		product, err := productRepo.DecrementStock(ctx, item.ProductID, item.Quantity)
		if errors.Is(err, repository.ErrInsufficientStock) {
			return model.Order{}, fmt.Errorf("insufficient stock for product %d: %w", item.ProductID, repository.ErrInsufficientStock)
		}
		if err != nil {
			return model.Order{}, fmt.Errorf("decrementing stock: %w", err)
		}

		orderItems = append(orderItems, model.OrderItem{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: product.PriceCents,
		})
		totalCents += product.PriceCents * int64(item.Quantity)
	}

	orderRepo := repository.NewPostgresOrderRepository(tx)
	order, err := orderRepo.Create(ctx, model.Order{
		UserID:     userID,
		Status:     model.OrderStatusPending,
		Items:      orderItems,
		TotalCents: totalCents,
	})
	if err != nil {
		return model.Order{}, fmt.Errorf("creating order: %w", err)
	}

	if err := cartRepo.ClearItems(ctx, cart.ID); err != nil {
		return model.Order{}, fmt.Errorf("clearing cart: %w", err)
	}

	body, err := json.Marshal(order)
	if err != nil {
		return model.Order{}, fmt.Errorf("encoding order for idempotency store: %w", err)
	}
	if err := idemRepo.Complete(ctx, idempotencyKey, 201, body); err != nil {
		return model.Order{}, fmt.Errorf("recording idempotency completion: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, fmt.Errorf("committing order: %w", err)
	}

	return order, nil
}

// GetOrder and ListOrders are plain reads — no transaction needed, since
// nothing about reading an order requires atomicity with anything else.
func (s *OrderService) GetOrder(ctx context.Context, userID, orderID int) (model.Order, error) {
	order, err := s.orderReader.GetByID(ctx, orderID)
	if err != nil {
		return model.Order{}, err
	}
	if order.UserID != userID {
		// Deliberately the same ErrNotFound as "doesn't exist" rather
		// than a distinct "forbidden" error — a user probing order IDs
		// that aren't theirs shouldn't be able to tell the difference
		// between "wrong ID" and "someone else's real order."
		return model.Order{}, repository.ErrNotFound
	}
	return order, nil
}

func (s *OrderService) ListOrders(ctx context.Context, userID int) ([]model.Order, error) {
	return s.orderReader.GetAllForUser(ctx, userID)
}
