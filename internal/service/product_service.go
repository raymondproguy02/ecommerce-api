package service

import (
	"context"
	"fmt"
	"strings"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

// ListProductsParams is the handler-facing, still-unvalidated version of
// a list request — straight from query params, as strings/ints, before
// this service applies defaults and whitelists.
type ListProductsParams struct {
	Page    int
	Limit   int
	Search  string
	SortBy  string
	SortDir string
}

// ListProductsResult carries pagination metadata back out, so the
// handler doesn't have to recompute page count from total/limit itself.
type ListProductsResult struct {
	Products []model.Product
	Page     int
	Limit    int
	Total    int
}

var allowedSortFields = map[string]bool{"id": true, "name": true, "price": true}

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// ListPage applies defaults and validates/whitelists SortBy and SortDir
// before they ever reach the repository. This is the layer boundary that
// matters: the repository trusts these values enough to put them
// directly into SQL text (see GetPage's comment on why), so nothing
// un-validated is allowed to cross into it.
func (s *ProductService) ListPage(ctx context.Context, p ListProductsParams) (ListProductsResult, error) {
	page := p.Page
	if page < 1 {
		page = 1
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100 // hard ceiling — an unbounded ?limit= is a self-inflicted DoS vector
	}

	sortBy := strings.ToLower(p.SortBy)
	if !allowedSortFields[sortBy] {
		sortBy = "id"
	}
	sortDir := strings.ToLower(p.SortDir)
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "asc"
	}

	products, total, err := s.repo.GetPage(ctx, repository.ProductListParams{
		Limit:        limit,
		Offset:       (page - 1) * limit,
		NameContains: strings.TrimSpace(p.Search),
		SortBy:       sortBy,
		SortDir:      sortDir,
	})
	if err != nil {
		return ListProductsResult{}, fmt.Errorf("listing products: %w", err)
	}

	return ListProductsResult{Products: products, Page: page, Limit: limit, Total: total}, nil
}

func (s *ProductService) Get(ctx context.Context, id int) (model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

// Create is intentionally not access-controlled beyond "authenticated" —
// there's no admin/owner role yet. That's a real, named gap, closed
// properly in Project 4's RBAC module, not pretended away here.
func (s *ProductService) Create(ctx context.Context, p model.Product) (model.Product, error) {
	if strings.TrimSpace(p.Name) == "" {
		return model.Product{}, fmt.Errorf("name is required: %w", ErrValidation)
	}
	if p.PriceCents < 0 {
		return model.Product{}, fmt.Errorf("price cannot be negative: %w", ErrValidation)
	}
	if p.Stock < 0 {
		return model.Product{}, fmt.Errorf("stock cannot be negative: %w", ErrValidation)
	}
	return s.repo.Create(ctx, p)
}
