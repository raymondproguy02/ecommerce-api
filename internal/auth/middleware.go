package auth

import (
	"context"
	"net/http"
	"strings"
)

// contextKey is an unexported type specifically so no other package can
// accidentally collide with this context key — a well-known Go idiom for
// context values.
type contextKey int

const userIDContextKey contextKey = iota

// Middleware returns HTTP middleware that verifies a Bearer token and, on
// success, injects the authenticated user's ID into the request context
// before calling next. On failure, it responds 401 and never calls next
// at all — the real handler doesn't run for an unauthenticated request.
//
// This is the same function-wrapping shape as any other middleware
// (logging, panic recovery): take an http.Handler, return an
// http.Handler that does something extra around it.
func Middleware(issuer *TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || token == "" {
				http.Error(w, `{"error":"missing or malformed Authorization header"}`, http.StatusUnauthorized)
				return
			}

			userID, err := issuer.Verify(token)
			if err != nil {
				http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext retrieves the authenticated user's ID, previously
// injected by Middleware. The bool return tells the caller whether it was
// actually present — a handler mounted behind Middleware should always
// find one, but this makes that assumption checkable instead of silent.
func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDContextKey).(int)
	return id, ok
}
