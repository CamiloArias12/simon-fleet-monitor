// Registers phones for alert pushes; logout removes the token so the phone stops getting another user's alerts.

package service

import (
	"context"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
)

type PushTokenService struct {
	tokens PushTokenStore
}

func NewPushTokenService(tokens PushTokenStore) *PushTokenService {
	return &PushTokenService{tokens: tokens}
}

func (s *PushTokenService) Register(ctx context.Context, userID uuid.UUID, req dto.RegisterPushTokenRequest) error {
	return s.tokens.Upsert(ctx, userID, req.Token, database.Platform(req.Platform))
}

func (s *PushTokenService) Unregister(ctx context.Context, userID uuid.UUID, token string) error {
	return s.tokens.Delete(ctx, userID, token)
}
