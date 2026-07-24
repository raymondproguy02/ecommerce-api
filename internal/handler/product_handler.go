package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) RegisterRoutes(mux *http.ServeMux, authMiddleware func(http.Handler) http.Handler) {
	// Reads are public — browsing a catalog shouldn't require an account.
	mux.HandleFunc("GET /v1/products", h.List)
	mux.HandleFunc("GET /v1/products/{id}", h.Get)
	// Creating a product is authenticated only — no admin/owner check yet.
	// See ProductService.Create's comment: that's Project 4's job.
	mux.Handle("POST /v1/products", authMiddleware(http.HandlerFunc(h.Create)))
}

type productListResponse struct {
	Data  []model.Product `json:"data"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Total int             `json:"total"`
}

// List handles GET /v1/products?page=1&limit=20&q=widget&sort=price&order=desc
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	params := service.ListProductsParams{
		Page:    atoiOrZero(q.Get("page")),
		Limit:   atoiOrZero(q.Get("limit")),
		Search:  q.Get("q"),
		SortBy:  q.Get("sort"),
		SortDir: q.Get("order"),
	}

	result, err := h.svc.ListPage(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		return
	}

	products := result.Products
	if products == nil {
		products = []model.Product{} // never emit `"data": null` for an empty page
	}

	writeJSON(w, http.StatusOK, productListResponse{
		Data:  products,
		Page:  result.Page,
		Limit: result.Limit,
		Total: result.Total,
	})
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "invalid product id")
		return
	}

	product, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, CodeNotFound, "product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, product)
}

type createProductRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	PriceCents  int64  `json:"price_cents"`
	Stock       int    `json:"stock"`
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
		return
	}

	product, err := h.svc.Create(r.Context(), model.Product{
		Name:        req.Name,
		Description: req.Description,
		PriceCents:  req.PriceCents,
		Stock:       req.Stock,
	})
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			writeError(w, http.StatusUnprocessableEntity, CodeValidationError, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

// atoiOrZero parses a query param that should be a positive int,
// treating anything invalid or absent as "not specified" — the service
// layer applies real defaults from there. A malformed ?page=abc
// shouldn't 400 an otherwise-fine request; it should just fall back to
// page 1, same as omitting it entirely.
func atoiOrZero(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
