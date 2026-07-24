package handler

import (
	"errors"
	"net/http"
	"strconv"

	"ecommerce-api/internal/auth"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// RegisterRoutes takes authMiddleware explicitly, the same shape as
// MeHandler — every route here requires an authenticated user, since an
// order always belongs to someone.
func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux, authMiddleware func(http.Handler) http.Handler) {
	mux.Handle("POST /v1/orders", authMiddleware(http.HandlerFunc(h.PlaceOrder)))
	mux.Handle("GET /v1/orders", authMiddleware(http.HandlerFunc(h.ListOrders)))
	mux.Handle("GET /v1/orders/{id}", authMiddleware(http.HandlerFunc(h.GetOrder)))
}

func (h *OrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, CodeInternal, "user not found in context")
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")

	order, err := h.svc.PlaceOrder(r.Context(), userID, idempotencyKey)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrIdempotencyKeyRequired):
			writeError(w, http.StatusBadRequest, CodeIdempotencyRequired, err.Error())
		case errors.Is(err, service.ErrIdempotencyKeyInFlight):
			writeError(w, http.StatusConflict, CodeIdempotencyInFlight, err.Error())
		case errors.Is(err, service.ErrEmptyCart):
			writeError(w, http.StatusUnprocessableEntity, CodeEmptyCart, err.Error())
		case errors.Is(err, repository.ErrInsufficientStock):
			writeError(w, http.StatusUnprocessableEntity, CodeInsufficientStock, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, CodeInternal, "user not found in context")
		return
	}

	orders, err := h.svc.ListOrders(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, CodeInternal, "user not found in context")
		return
	}

	orderID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "invalid order id")
		return
	}

	order, err := h.svc.GetOrder(r.Context(), userID, orderID)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, CodeNotFound, "order not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, order)
}
