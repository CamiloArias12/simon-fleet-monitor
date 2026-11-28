package mocks

import (
	"context"

	"simon-fleet-api/pkg/dto"

	"github.com/stretchr/testify/mock"
)

// MessagePublisher mocks service.MessagePublisher.
type MessagePublisher struct{ mock.Mock }

func (m *MessagePublisher) Publish(ctx context.Context, queueName string, body []byte) error {
	return m.Called(ctx, queueName, body).Error(0)
}

// DeviceKeyStore mocks service.DeviceKeyStore.
type DeviceKeyStore struct{ mock.Mock }

func (m *DeviceKeyStore) FindByAPIKeyHash(ctx context.Context, hash string) (dto.DeviceIdentity, error) {
	args := m.Called(ctx, hash)
	v, _ := args.Get(0).(dto.DeviceIdentity)
	return v, args.Error(1)
}

// TelemetryService mocks handler.TelemetryService.
type TelemetryService struct{ mock.Mock }

func (m *TelemetryService) Ingest(ctx context.Context, vehicle dto.DeviceIdentity, req dto.TelemetryRequest) (dto.TelemetryResponse, error) {
	args := m.Called(ctx, vehicle, req)
	res, _ := args.Get(0).(dto.TelemetryResponse)
	return res, args.Error(1)
}

// DeviceAuthenticator mocks initialize.DeviceAuthenticator.
type DeviceAuthenticator struct{ mock.Mock }

func (m *DeviceAuthenticator) Authenticate(ctx context.Context, plainKey string) (dto.DeviceIdentity, error) {
	args := m.Called(ctx, plainKey)
	v, _ := args.Get(0).(dto.DeviceIdentity)
	return v, args.Error(1)
}
