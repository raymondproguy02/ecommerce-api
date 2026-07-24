package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken covers every way a token can fail verification —
// expired, bad signature, malformed. Deliberately one error, not several:
// the caller's response to any of these is identical (reject with 401),
// so there's no reason for the handler to distinguish them.
var ErrInvalidToken = errors.New("invalid or expired token")

// claims is the JWT payload. Keep this minimal — the payload is
// base64-encoded, not encrypted, so anyone holding the token can decode
// and read it. UserID is fine here. A password hash or anything secret
// would not be.
type claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

// TokenIssuer wraps the secret used to sign and verify tokens. Holding it
// in a struct (instead of a package-level variable) keeps it explicit and
// testable — tests can construct a TokenIssuer with their own throwaway
// secret instead of depending on global state.
type TokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

// NewTokenIssuer requires a non-empty secret. ttl should be short —
// minutes to a few hours, not days. A leaked short-lived token is a much
// smaller problem than a leaked long-lived one.
func NewTokenIssuer(secret string, ttl time.Duration) (*TokenIssuer, error) {
	if secret == "" {
		return nil, errors.New("jwt secret must not be empty")
	}
	if ttl <= 0 {
		return nil, errors.New("token ttl must be positive")
	}
	return &TokenIssuer{secret: []byte(secret), ttl: ttl}, nil
}

// Issue returns a signed JWT for the given user ID.
func (i *TokenIssuer) Issue(userID int) (string, error) {
	now := time.Now()
	c := claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString(i.secret)
}

// Verify parses and validates a token string, returning the user ID it
// was issued for. Returns ErrInvalidToken for any failure — expired,
// tampered, or malformed — never the underlying library error, so
// callers have one thing to check.
func (i *TokenIssuer) Verify(tokenString string) (int, error) {
	token, err := jwt.ParseWithClaims(tokenString, &claims{}, func(t *jwt.Token) (any, error) {
		return i.secret, nil
	})
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}

	c, ok := token.Claims.(*claims)
	if !ok {
		return 0, ErrInvalidToken
	}
	return c.UserID, nil
}
