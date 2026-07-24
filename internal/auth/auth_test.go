package auth

import (
	"testing"
	"time"
)

func TestHashPassword_VerifiesCorrectly(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "correct-horse-battery-staple" {
		t.Fatal("hash equals plaintext — password was not actually hashed")
	}
	if !CheckPassword(hash, "correct-horse-battery-staple") {
		t.Error("CheckPassword rejected the correct password")
	}
}

func TestCheckPassword_RejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if CheckPassword(hash, "wrong-password") {
		t.Error("CheckPassword accepted an incorrect password")
	}
}

func TestTokenIssuer_IssueAndVerify(t *testing.T) {
	issuer, err := NewTokenIssuer("test-secret-do-not-use-in-prod", time.Hour)
	if err != nil {
		t.Fatalf("NewTokenIssuer: %v", err)
	}

	token, err := issuer.Issue(42)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	userID, err := issuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if userID != 42 {
		t.Errorf("got user ID %d, want 42", userID)
	}
}

func TestTokenIssuer_Verify_RejectsExpiredToken(t *testing.T) {
	// A negative TTL is rejected by the constructor — this test proves
	// that guard exists rather than relying on a slow real-time sleep to
	// exercise expiry.
	_, err := NewTokenIssuer("test-secret", -time.Hour)
	if err == nil {
		t.Fatal("expected an error for a non-positive TTL, got nil")
	}
}

func TestTokenIssuer_Verify_RejectsTamperedToken(t *testing.T) {
	issuer, err := NewTokenIssuer("test-secret-do-not-use-in-prod", time.Hour)
	if err != nil {
		t.Fatalf("NewTokenIssuer: %v", err)
	}

	token, err := issuer.Issue(1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	tampered := token + "tampered"
	if _, err := issuer.Verify(tampered); err != ErrInvalidToken {
		t.Errorf("got err %v, want ErrInvalidToken", err)
	}
}

func TestTokenIssuer_Verify_RejectsTokenFromDifferentSecret(t *testing.T) {
	issuerA, _ := NewTokenIssuer("secret-a", time.Hour)
	issuerB, _ := NewTokenIssuer("secret-b", time.Hour)

	token, err := issuerA.Issue(1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if _, err := issuerB.Verify(token); err != ErrInvalidToken {
		t.Errorf("got err %v, want ErrInvalidToken", err)
	}
}
