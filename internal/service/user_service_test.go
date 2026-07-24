package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ecommerce-api/internal/auth"
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

// fakeUserRepository satisfies repository.UserRepository entirely in
// memory — the same pattern your CRUD practice apps used for unit
// testing. This is what lets these tests run instantly with no database,
// while the integration tests in Module 1.2 separately prove the real
// SQL works.
type fakeUserRepository struct {
	byEmail map[string]model.User
	nextID  int
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{byEmail: make(map[string]model.User), nextID: 1}
}

func (f *fakeUserRepository) Create(_ context.Context, u model.User) (model.User, error) {
	u.ID = f.nextID
	f.nextID++
	u.CreatedAt = time.Now()
	f.byEmail[u.Email] = u
	return u, nil
}

func (f *fakeUserRepository) GetByID(_ context.Context, id int) (model.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, repository.ErrNotFound
}

func (f *fakeUserRepository) GetByEmail(_ context.Context, email string) (model.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

func newTestUserService() *UserService {
	issuer, _ := auth.NewTokenIssuer("test-secret", time.Hour)
	return NewUserService(newFakeUserRepository(), issuer)
}

func TestUserService_Register_Success(t *testing.T) {
	svc := newTestUserService()

	u, err := svc.Register(context.Background(), "person@example.com", "password123")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.Email != "person@example.com" {
		t.Errorf("got email %q, want %q", u.Email, "person@example.com")
	}
	if u.PasswordHash == "" || u.PasswordHash == "password123" {
		t.Error("password was not hashed before storing")
	}
}

func TestUserService_Register_RejectsShortPassword(t *testing.T) {
	svc := newTestUserService()

	_, err := svc.Register(context.Background(), "person@example.com", "short")
	if !errors.Is(err, ErrValidation) {
		t.Errorf("got err %v, want ErrValidation", err)
	}
}

func TestUserService_Register_RejectsInvalidEmail(t *testing.T) {
	svc := newTestUserService()

	_, err := svc.Register(context.Background(), "not-an-email", "password123")
	if !errors.Is(err, ErrValidation) {
		t.Errorf("got err %v, want ErrValidation", err)
	}
}

func TestUserService_Register_RejectsDuplicateEmail(t *testing.T) {
	svc := newTestUserService()
	ctx := context.Background()

	if _, err := svc.Register(ctx, "person@example.com", "password123"); err != nil {
		t.Fatalf("first Register: %v", err)
	}

	_, err := svc.Register(ctx, "person@example.com", "password456")
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Errorf("got err %v, want ErrEmailAlreadyExists", err)
	}
}

func TestUserService_Login_Success(t *testing.T) {
	svc := newTestUserService()
	ctx := context.Background()

	if _, err := svc.Register(ctx, "person@example.com", "password123"); err != nil {
		t.Fatalf("Register: %v", err)
	}

	token, err := svc.Login(ctx, "person@example.com", "password123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if token == "" {
		t.Error("expected a non-empty token")
	}
}

func TestUserService_Login_RejectsWrongPassword(t *testing.T) {
	svc := newTestUserService()
	ctx := context.Background()

	if _, err := svc.Register(ctx, "person@example.com", "password123"); err != nil {
		t.Fatalf("Register: %v", err)
	}

	_, err := svc.Login(ctx, "person@example.com", "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("got err %v, want ErrInvalidCredentials", err)
	}
}

func TestUserService_Login_RejectsUnknownEmail(t *testing.T) {
	svc := newTestUserService()

	_, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("got err %v, want ErrInvalidCredentials", err)
	}
}
