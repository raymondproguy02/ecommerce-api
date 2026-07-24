package service

import (
	"context"
	"errors"
	"testing"
)

// TestUserService_Register_Validation is the canonical table-driven test
// for this project — see Module 1.6 docs. Instead of one test function
// per invalid input (which is what the earlier, individual tests in
// user_service_test.go do), every case lives in one slice, run through
// one loop with t.Run. Adding a new validation rule later means adding
// one row here, not one new function.
func TestUserService_Register_Validation(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		password  string
		wantErr   bool
		wantErrIs error
	}{
		{
			name:     "valid input succeeds",
			email:    "person@example.com",
			password: "password123",
			wantErr:  false,
		},
		{
			name:      "empty email is rejected",
			email:     "",
			password:  "password123",
			wantErr:   true,
			wantErrIs: ErrValidation,
		},
		{
			name:      "email missing @ is rejected",
			email:     "not-an-email",
			password:  "password123",
			wantErr:   true,
			wantErrIs: ErrValidation,
		},
		{
			name:      "password under 8 characters is rejected",
			email:     "person2@example.com",
			password:  "short",
			wantErr:   true,
			wantErrIs: ErrValidation,
		},
		{
			name:      "empty password is rejected",
			email:     "person3@example.com",
			password:  "",
			wantErr:   true,
			wantErrIs: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestUserService() // fresh fake repo per case — no cross-case pollution

			_, err := svc.Register(context.Background(), tt.email, tt.password)

			if tt.wantErr && err == nil {
				t.Fatalf("Register(%q, %q): expected an error, got nil", tt.email, tt.password)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Register(%q, %q): unexpected error: %v", tt.email, tt.password, err)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("Register(%q, %q): got err %v, want it to wrap %v", tt.email, tt.password, err, tt.wantErrIs)
			}
		})
	}
}
