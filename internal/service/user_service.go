package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ecommerce-api/internal/auth"
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

var (
	ErrValidation         = errors.New("validation error")
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// UserService owns registration and login. It's the only place that
// touches both the repository and the auth package — handlers never call
// auth.HashPassword or auth.TokenIssuer directly.
type UserService struct {
	repo   repository.UserRepository
	issuer *auth.TokenIssuer
}

func NewUserService(repo repository.UserRepository, issuer *auth.TokenIssuer) *UserService {
	return &UserService{repo: repo, issuer: issuer}
}

// Register creates a new user. Returns ErrEmailAlreadyExists if the email
// is taken — checked by attempting the lookup first rather than relying
// solely on the database's UNIQUE constraint, so the error is specific
// and predictable rather than a raw driver error bubbling up.
func (s *UserService) Register(ctx context.Context, email, password string) (model.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return model.User{}, fmt.Errorf("valid email is required: %w", ErrValidation)
	}
	if len(password) < 8 {
		return model.User{}, fmt.Errorf("password must be at least 8 characters: %w", ErrValidation)
	}

	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return model.User{}, ErrEmailAlreadyExists
	} else if !errors.Is(err, repository.ErrNotFound) {
		return model.User{}, fmt.Errorf("checking existing email: %w", err)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return model.User{}, fmt.Errorf("hashing password: %w", err)
	}

	return s.repo.Create(ctx, model.User{Email: email, PasswordHash: hash})
}

// Login verifies credentials and returns a signed JWT. Deliberately
// returns the same ErrInvalidCredentials whether the email doesn't exist
// or the password is wrong — distinguishing the two in the response
// would tell an attacker which emails are registered.
func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	u, err := s.repo.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("looking up user: %w", err)
	}

	if !auth.CheckPassword(u.PasswordHash, password) {
		return "", ErrInvalidCredentials
	}

	token, err := s.issuer.Issue(u.ID)
	if err != nil {
		return "", fmt.Errorf("issuing token: %w", err)
	}
	return token, nil
}
