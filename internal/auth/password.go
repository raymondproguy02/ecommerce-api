// Package auth holds everything related to proving identity: password
// hashing, JWT issuance/verification, and the HTTP middleware that
// enforces it. It knows about tokens and hashes — it does not know about
// users, orders, or HTTP routes for those; that's handler/service's job.
package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword returns a bcrypt hash of the given plaintext password.
// The database only ever stores this return value — see model.User's
// PasswordHash field and its json:"-" tag from Module 1.1.
func HashPassword(plaintext string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword reports whether plaintext matches the given hash.
// Notice there is no "decrypt" here — bcrypt hashes aren't reversible by
// design. Verifying a password means re-hashing the attempt and letting
// bcrypt compare it against the stored hash, never recovering the
// original password.
func CheckPassword(hash, plaintext string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext))
	return err == nil
}
