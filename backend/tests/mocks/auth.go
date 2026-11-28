// Package mocks holds testify mocks for the interfaces declared by services
// and handlers.
package mocks

import (
	"context"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// UserStore mocks service.UserStore.
type UserStore struct{ mock.Mock }

func (m *UserStore) FindByEmail(ctx context.Context, email string) (*database.User, error) {
	args := m.Called(ctx, email)
	user, _ := args.Get(0).(*database.User)
	return user, args.Error(1)
}

func (m *UserStore) FindByID(ctx context.Context, id uuid.UUID) (*database.User, error) {
	args := m.Called(ctx, id)
	user, _ := args.Get(0).(*database.User)
	return user, args.Error(1)
}

// AuthService mocks handler.AuthService.
type AuthService struct{ mock.Mock }

func (m *AuthService) Login(ctx context.Context, email, password string) (dto.LoginResponse, error) {
	args := m.Called(ctx, email, password)
	res, _ := args.Get(0).(dto.LoginResponse)
	return res, args.Error(1)
}

func (m *AuthService) Me(ctx context.Context, userID uuid.UUID) (dto.UserResponse, error) {
	args := m.Called(ctx, userID)
	res, _ := args.Get(0).(dto.UserResponse)
	return res, args.Error(1)
}

// RateLimiter mocks initialize.RateLimiter.
type RateLimiter struct{ mock.Mock }

func (m *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	args := m.Called(ctx, key, limit, window)
	retry, _ := args.Get(1).(time.Duration)
	return args.Bool(0), retry, args.Error(2)
}
