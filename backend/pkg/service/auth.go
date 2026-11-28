// Login and current user. Unknown emails are checked against a dummy hash so they cost the same bcrypt time.

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
)

type AuthService struct {
	users     UserStore
	tokens    TokenIssuer
	dummyHash string
}

func NewAuthService(users UserStore, tokens TokenIssuer) (*AuthService, error) {
	dummy, err := security.HashPassword("timing-equalizer")
	if err != nil {
		return nil, fmt.Errorf("preparing auth service: %w", err)
	}
	return &AuthService{users: users, tokens: tokens, dummyHash: dummy}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (dto.LoginResponse, error) {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, database.ErrNotFound) {
		security.CheckPassword(s.dummyHash, password)
		return dto.LoginResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if !security.CheckPassword(user.PasswordHash, password) {
		return dto.LoginResponse{}, ErrInvalidCredentials
	}

	token, claims, err := s.tokens.Issue(user.ID.String(), user.Email, security.Role(user.Role))
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("issuing token: %w", err)
	}
	return dto.LoginResponse{
		Token:     token,
		ExpiresAt: time.Unix(claims.ExpiresAt, 0).UTC(),
		User:      toUserResponse(user),
	}, nil
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (dto.UserResponse, error) {
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, database.ErrNotFound) {
		return dto.UserResponse{}, ErrUserNotFound
	}
	if err != nil {
		return dto.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
