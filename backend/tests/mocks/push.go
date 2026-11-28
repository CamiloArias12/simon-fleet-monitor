package mocks

import (
	"context"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// PushTokenStore mocks service.PushTokenStore.
type PushTokenStore struct{ mock.Mock }

func (m *PushTokenStore) Upsert(ctx context.Context, userID uuid.UUID, token string, platform database.Platform) error {
	return m.Called(ctx, userID, token, platform).Error(0)
}

func (m *PushTokenStore) Delete(ctx context.Context, userID uuid.UUID, token string) error {
	return m.Called(ctx, userID, token).Error(0)
}

// AdminTokenStore mocks service.AdminTokenStore.
type AdminTokenStore struct{ mock.Mock }

func (m *AdminTokenStore) AdminTokens(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	t, _ := args.Get(0).([]string)
	return t, args.Error(1)
}

func (m *AdminTokenStore) DeleteTokens(ctx context.Context, tokens []string) error {
	return m.Called(ctx, tokens).Error(0)
}

// PushSender mocks service.PushSender.
type PushSender struct{ mock.Mock }

func (m *PushSender) Send(ctx context.Context, tokens []string, n dto.PushNotification) ([]string, error) {
	args := m.Called(ctx, tokens, n)
	inv, _ := args.Get(0).([]string)
	return inv, args.Error(1)
}

// PushTokenService mocks handler.PushTokenService.
type PushTokenService struct{ mock.Mock }

func (m *PushTokenService) Register(ctx context.Context, userID uuid.UUID, req dto.RegisterPushTokenRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *PushTokenService) Unregister(ctx context.Context, userID uuid.UUID, token string) error {
	return m.Called(ctx, userID, token).Error(0)
}
