package model

import "time"

// User represents a registered account. PasswordHash is never serialized
// to JSON — see the `json:"-"` tag — so it can never leak in an API
// response even if a handler accidentally returns the whole struct.
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
