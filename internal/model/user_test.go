package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestUser_PasswordHashNeverSerialized guards against a very specific,
// very common bug: someone later removing the `json:"-"` tag, or adding a
// new handler that does `json.NewEncoder(w).Encode(user)` on the raw
// struct instead of a response DTO. This test fails loudly if that
// happens.
func TestUser_PasswordHashNeverSerialized(t *testing.T) {
	u := User{
		ID:           1,
		Email:        "person@example.com",
		PasswordHash: "super-secret-hash-should-never-appear",
		CreatedAt:    time.Now(),
	}

	data, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	if strings.Contains(string(data), "super-secret-hash-should-never-appear") {
		t.Fatalf("PasswordHash leaked into JSON output: %s", data)
	}
	if strings.Contains(string(data), "PasswordHash") {
		t.Fatalf("PasswordHash field name present in JSON output: %s", data)
	}
}

func TestOrderStatus_ValidValues(t *testing.T) {
	valid := map[OrderStatus]bool{
		OrderStatusPending:   true,
		OrderStatusPaid:      true,
		OrderStatusShipped:   true,
		OrderStatusCancelled: true,
	}

	for status := range valid {
		if string(status) == "" {
			t.Errorf("order status constant has empty value")
		}
	}
}
