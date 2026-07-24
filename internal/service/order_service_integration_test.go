//go:build integration

// PlaceOrder's entire job is coordinating a database transaction across
// three tables. That's not meaningfully testable against fake
// repositories — a fake would have to reimplement transaction semantics
// itself, at which point it's not really faking anything anymore. So,
// unlike UserService (Module 1.3), this is tested here against real
// Postgres instead. See docs/module-1.4.md for the reasoning written out.
//
// Run:
//   docker compose up -d
//   apply migrations/0001_init.up.sql and 0002_idempotency_keys.up.sql
//   TEST_DATABASE_DSN="postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable" \
//     go test -tags=integration ./internal/service/...
package service_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"ecommerce-api/internal/db"
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

func mustConnect(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set; skipping integration test")
	}
	conn, err := db.Connect(db.DefaultConfig(dsn))
	if err != nil {
		t.Fatalf("connecting to test database: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// uniqueEmail avoids collisions with the UNIQUE constraint on
// users.email across repeated test runs against the same database.
func uniqueEmail(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("%s-%d@example.com", t.Name(), time.Now().UnixNano())
}

func TestOrderService_PlaceOrder_HappyPath(t *testing.T) {
	conn := mustConnect(t)
	ctx := context.Background()

	userRepo := repository.NewPostgresUserRepository(conn)
	productRepo := repository.NewPostgresProductRepository(conn)
	cartRepo := repository.NewPostgresCartRepository(conn)
	orderRepo := repository.NewPostgresOrderRepository(conn)
	orderSvc := service.NewOrderService(conn, orderRepo)

	user, err := userRepo.Create(ctx, model.User{Email: uniqueEmail(t), PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating test user: %v", err)
	}

	product, err := productRepo.Create(ctx, model.Product{Name: "Widget", PriceCents: 500, Stock: 10})
	if err != nil {
		t.Fatalf("creating test product: %v", err)
	}

	cart, err := cartRepo.GetOrCreateForUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("creating cart: %v", err)
	}
	if err := cartRepo.AddItem(ctx, cart.ID, product.ID, 3); err != nil {
		t.Fatalf("adding cart item: %v", err)
	}

	order, err := orderSvc.PlaceOrder(ctx, user.ID, "test-key-happy-path")
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if order.TotalCents != 1500 {
		t.Errorf("got total %d, want 1500", order.TotalCents)
	}

	updatedProduct, err := productRepo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("re-fetching product: %v", err)
	}
	if updatedProduct.Stock != 7 {
		t.Errorf("got stock %d, want 7", updatedProduct.Stock)
	}

	remainingCart, err := cartRepo.GetWithItems(ctx, cart.ID)
	if err != nil {
		t.Fatalf("re-fetching cart: %v", err)
	}
	if len(remainingCart.Items) != 0 {
		t.Errorf("expected cart to be cleared, still has %d items", len(remainingCart.Items))
	}
}

func TestOrderService_PlaceOrder_InsufficientStock(t *testing.T) {
	conn := mustConnect(t)
	ctx := context.Background()

	userRepo := repository.NewPostgresUserRepository(conn)
	productRepo := repository.NewPostgresProductRepository(conn)
	cartRepo := repository.NewPostgresCartRepository(conn)
	orderRepo := repository.NewPostgresOrderRepository(conn)
	orderSvc := service.NewOrderService(conn, orderRepo)

	user, err := userRepo.Create(ctx, model.User{Email: uniqueEmail(t), PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating test user: %v", err)
	}
	product, err := productRepo.Create(ctx, model.Product{Name: "Scarce Widget", PriceCents: 500, Stock: 1})
	if err != nil {
		t.Fatalf("creating test product: %v", err)
	}
	cart, err := cartRepo.GetOrCreateForUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("creating cart: %v", err)
	}
	if err := cartRepo.AddItem(ctx, cart.ID, product.ID, 5); err != nil {
		t.Fatalf("adding cart item: %v", err)
	}

	_, err = orderSvc.PlaceOrder(ctx, user.ID, "test-key-insufficient-stock")
	if !errors.Is(err, repository.ErrInsufficientStock) {
		t.Fatalf("got err %v, want repository.ErrInsufficientStock", err)
	}

	// The whole transaction must have rolled back — stock should be
	// untouched, not partially decremented.
	unchangedProduct, err := productRepo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("re-fetching product: %v", err)
	}
	if unchangedProduct.Stock != 1 {
		t.Errorf("got stock %d after failed order, want 1 (unchanged)", unchangedProduct.Stock)
	}
}

func TestOrderService_PlaceOrder_IdempotentRetryReturnsOriginal(t *testing.T) {
	conn := mustConnect(t)
	ctx := context.Background()

	userRepo := repository.NewPostgresUserRepository(conn)
	productRepo := repository.NewPostgresProductRepository(conn)
	cartRepo := repository.NewPostgresCartRepository(conn)
	orderRepo := repository.NewPostgresOrderRepository(conn)
	orderSvc := service.NewOrderService(conn, orderRepo)

	user, err := userRepo.Create(ctx, model.User{Email: uniqueEmail(t), PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("creating test user: %v", err)
	}
	product, err := productRepo.Create(ctx, model.Product{Name: "Widget", PriceCents: 500, Stock: 10})
	if err != nil {
		t.Fatalf("creating test product: %v", err)
	}
	cart, err := cartRepo.GetOrCreateForUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("creating cart: %v", err)
	}
	if err := cartRepo.AddItem(ctx, cart.ID, product.ID, 2); err != nil {
		t.Fatalf("adding cart item: %v", err)
	}

	key := "test-key-idempotent-retry"
	first, err := orderSvc.PlaceOrder(ctx, user.ID, key)
	if err != nil {
		t.Fatalf("first PlaceOrder: %v", err)
	}

	// Cart is now empty, so a *fresh* order would fail with ErrEmptyCart.
	// Retrying with the same key should instead short-circuit and return
	// the original order — proving it never tried to process again.
	second, err := orderSvc.PlaceOrder(ctx, user.ID, key)
	if err != nil {
		t.Fatalf("retried PlaceOrder: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("retry returned order %d, want original order %d", second.ID, first.ID)
	}

	finalProduct, err := productRepo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("re-fetching product: %v", err)
	}
	if finalProduct.Stock != 8 {
		t.Errorf("got stock %d after retry, want 8 (decremented once, not twice)", finalProduct.Stock)
	}
}
