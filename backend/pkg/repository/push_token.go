// Phone push tokens in PostgreSQL; a token moves to the new user when someone else logs in on that phone.

package repository

import (
	"context"

	"simon-fleet-api/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PushTokenRepository struct {
	db *gorm.DB
}

func NewPushTokenRepository(db *gorm.DB) *PushTokenRepository {
	return &PushTokenRepository{db: db}
}

func (r *PushTokenRepository) Upsert(ctx context.Context, userID uuid.UUID, token string, platform database.Platform) error {
	row := database.PushToken{UserID: userID, Token: token, Platform: platform}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "token"}},
		DoUpdates: clause.AssignmentColumns([]string{"user_id", "platform", "updated_at"}),
	}).Create(&row).Error
}

func (r *PushTokenRepository) Delete(ctx context.Context, userID uuid.UUID, token string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND token = ?", userID, token).
		Delete(&database.PushToken{}).Error
}

func (r *PushTokenRepository) AdminTokens(ctx context.Context) ([]string, error) {
	var tokens []string
	err := r.db.WithContext(ctx).
		Model(&database.PushToken{}).
		Joins("JOIN users u ON u.id = push_tokens.user_id").
		Where("u.role = ?", database.UserRoleAdmin).
		Pluck("push_tokens.token", &tokens).Error
	return tokens, err
}

func (r *PushTokenRepository) DeleteTokens(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Where("token IN ?", tokens).Delete(&database.PushToken{}).Error
}
