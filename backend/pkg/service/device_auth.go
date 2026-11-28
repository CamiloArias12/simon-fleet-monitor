// Device authentication: only the SHA-256 of the key is ever compared or stored. The identity carries the
// device's vehicle, so telemetry is processed per vehicle.

package service

import (
	"context"
	"errors"
	"strings"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"
)

type DeviceAuthService struct {
	devices DeviceKeyStore
}

func NewDeviceAuthService(devices DeviceKeyStore) *DeviceAuthService {
	return &DeviceAuthService{devices: devices}
}

func (s *DeviceAuthService) Authenticate(ctx context.Context, plainKey string) (dto.DeviceIdentity, error) {
	if !strings.HasPrefix(plainKey, security.DeviceKeyPrefix) {
		return dto.DeviceIdentity{}, ErrInvalidDeviceKey
	}
	device, err := s.devices.FindByAPIKeyHash(ctx, security.HashDeviceKey(plainKey))
	if errors.Is(err, database.ErrNotFound) {
		return dto.DeviceIdentity{}, ErrInvalidDeviceKey
	}
	return device, err
}
