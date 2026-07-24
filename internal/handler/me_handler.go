package handler

import (
	"net/http"

	"ecommerce-api/internal/auth"
)

// MeHandler is a minimal example of a protected route — its only purpose
// is proving the auth middleware works end to end. Real protected routes
// (cart, orders) follow the same pattern: read the user ID out of
// context, never out of a request body or query param, since the
// context value is the one thing that's cryptographically guaranteed to
// match the verified token.
type MeHandler struct{}

func NewMeHandler() *MeHandler {
	return &MeHandler{}
}

func (h *MeHandler) RegisterRoutes(mux *http.ServeMux, authMiddleware func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/me", authMiddleware(http.HandlerFunc(h.Me)))
}

func (h *MeHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		// Should be unreachable if this route is only ever mounted behind
		// authMiddleware — but checked explicitly rather than assumed.
		writeError(w, http.StatusInternalServerError, CodeInternal, "user not found in context")
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{"user_id": userID})
}
