//go:build integration

// Run with a real Postgres available:
//   docker compose up -d
//   go run <migration tool> up   (apply migrations/0001_init.up.sql)
//   TEST_DATABASE_DSN="postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable" \
//     go test -tags=integration ./internal/repository/...
//
// Plain `go test ./...` (no -tags=integration) skips this file entirely —
// it's excluded from the build, not just skipped at runtime. That's what
// keeps the fast, no-database test suite (Module 1.1's tests, and future
// service-layer tests against a fake repository) separate from this
// slower, real-database suite.
package repository_test

import (
	"context"
	"os"
	"testing"

	"ecommerce-api/internal/db"
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

func TestPostgresProductRepository_CreateAndGet(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set; skipping integration test")
	}

	conn, err := db.Connect(db.DefaultConfig(dsn))
	if err != nil {
		t.Fatalf("connecting to test database: %v", err)
	}
	defer conn.Close()

	repo := repository.NewPostgresProductRepository(conn)
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Product{
		Name:        "Test Widget",
		Description: "Created by an integration test",
		PriceCents:  1999,
		Stock:       10,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected a non-zero ID after Create")
	}

	fetched, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if fetched.Name != "Test Widget" {
		t.Errorf("got name %q, want %q", fetched.Name, "Test Widget")
	}
	if fetched.PriceCents != 1999 {
		t.Errorf("got price_cents %d, want 1999", fetched.PriceCents)
	}

	t.Cleanup(func() {
		_ = repo.Delete(ctx, created.ID)
	})
}

func TestPostgresProductRepository_GetByID_NotFound(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set; skipping integration test")
	}

	conn, err := db.Connect(db.DefaultConfig(dsn))
	if err != nil {
		t.Fatalf("connecting to test database: %v", err)
	}
	defer conn.Close()

	repo := repository.NewPostgresProductRepository(conn)

	_, err = repo.GetByID(context.Background(), 999999)
	if err != repository.ErrNotFound {
		t.Errorf("got err %v, want repository.ErrNotFound", err)
	}
}
