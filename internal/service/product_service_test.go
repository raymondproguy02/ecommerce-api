package service

import (
	"context"
	"testing"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

// fakeProductRepository captures the ProductListParams it was called
// with, so these tests can assert on what the service computed —
// defaults applied, invalid sort fields rejected — without needing a
// database.
type fakeProductRepository struct {
	lastParams repository.ProductListParams
}

func (f *fakeProductRepository) Create(_ context.Context, p model.Product) (model.Product, error) {
	return p, nil
}
func (f *fakeProductRepository) GetByID(_ context.Context, id int) (model.Product, error) {
	return model.Product{ID: id}, nil
}
func (f *fakeProductRepository) GetAll(_ context.Context) ([]model.Product, error) {
	return nil, nil
}
func (f *fakeProductRepository) GetPage(_ context.Context, p repository.ProductListParams) ([]model.Product, int, error) {
	f.lastParams = p
	return nil, 0, nil
}
func (f *fakeProductRepository) Update(_ context.Context, id int, p model.Product) (model.Product, error) {
	return p, nil
}
func (f *fakeProductRepository) Delete(_ context.Context, id int) error { return nil }
func (f *fakeProductRepository) DecrementStock(_ context.Context, id, qty int) (model.Product, error) {
	return model.Product{ID: id}, nil
}

func TestProductService_ListPage_AppliesDefaults(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.ListPage(context.Background(), ListProductsParams{})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}

	if repo.lastParams.Limit != 20 {
		t.Errorf("got limit %d, want default 20", repo.lastParams.Limit)
	}
	if repo.lastParams.Offset != 0 {
		t.Errorf("got offset %d, want 0 for page 1", repo.lastParams.Offset)
	}
	if repo.lastParams.SortBy != "id" {
		t.Errorf("got sort %q, want default %q", repo.lastParams.SortBy, "id")
	}
	if repo.lastParams.SortDir != "asc" {
		t.Errorf("got dir %q, want default %q", repo.lastParams.SortDir, "asc")
	}
}

func TestProductService_ListPage_ClampsExcessiveLimit(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.ListPage(context.Background(), ListProductsParams{Limit: 5000})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}

	if repo.lastParams.Limit != 100 {
		t.Errorf("got limit %d, want clamped ceiling 100", repo.lastParams.Limit)
	}
}

func TestProductService_ListPage_ComputesOffsetFromPage(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.ListPage(context.Background(), ListProductsParams{Page: 3, Limit: 10})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}

	if repo.lastParams.Offset != 20 {
		t.Errorf("got offset %d, want 20 for page 3 at limit 10", repo.lastParams.Offset)
	}
}

// TestProductService_ListPage_RejectsUnknownSortField is the important
// one: an unrecognized ?sort= value must fall back to a safe default,
// never pass through to the repository — which puts SortBy directly into
// SQL text (see product_repository.go's GetPage comment on why it can't
// be parameterized).
func TestProductService_ListPage_RejectsUnknownSortField(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.ListPage(context.Background(), ListProductsParams{
		SortBy:  "id; DROP TABLE products;--",
		SortDir: "desc",
	})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}

	if repo.lastParams.SortBy != "id" {
		t.Errorf("got sort %q, want unrecognized input rejected to default %q", repo.lastParams.SortBy, "id")
	}
	if repo.lastParams.SortDir != "desc" {
		t.Errorf("got dir %q, want valid value passed through", repo.lastParams.SortDir)
	}
}

func TestProductService_Create_RejectsEmptyName(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.Create(context.Background(), model.Product{Name: "", PriceCents: 100})
	if err == nil {
		t.Fatal("expected an error for empty name, got nil")
	}
}

func TestProductService_Create_RejectsNegativePrice(t *testing.T) {
	repo := &fakeProductRepository{}
	svc := NewProductService(repo)

	_, err := svc.Create(context.Background(), model.Product{Name: "Widget", PriceCents: -1})
	if err == nil {
		t.Fatal("expected an error for negative price, got nil")
	}
}
