// Interfaces the HTTP middleware depends on (token verification, rate limiting, device auth).

package initialize

import (
	"context"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"
)

type TokenVerifier interface {
	Verify(token string) (security.Claims, error)
}

type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error)
}

type DeviceAuthenticator interface {
	Authenticate(ctx context.Context, plainKey string) (dto.DeviceIdentity, error)
}
