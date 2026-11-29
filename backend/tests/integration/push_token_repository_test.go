//go:build integration

// PushTokenRepository against PostgreSQL: pushes go only to admin phones, a token moves with its phone and
// tokens FCM reports as invalid are removed.

package integration

import (
	"testing"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminTokensSkipsViewers(t *testing.T) {
	reset(t)
	admin := seedUser(t, "admin@simon.co", database.UserRoleAdmin)
	viewer := seedUser(t, "viewer@simon.co", database.UserRoleViewer)
	repo := repository.NewPushTokenRepository(db)
	require.NoError(t, repo.Upsert(ctx, admin.ID, "admin-phone", database.PlatformAndroid))
	require.NoError(t, repo.Upsert(ctx, viewer.ID, "viewer-phone", database.PlatformIOS))

	tokens, err := repo.AdminTokens(ctx)

	require.NoError(t, err)
	assert.Equal(t, []string{"admin-phone"}, tokens)
}

func TestUpsertMovesATokenToTheUserWhoLoggedIn(t *testing.T) {
	reset(t)
	admin := seedUser(t, "admin@simon.co", database.UserRoleAdmin)
	viewer := seedUser(t, "viewer@simon.co", database.UserRoleViewer)
	repo := repository.NewPushTokenRepository(db)
	require.NoError(t, repo.Upsert(ctx, admin.ID, "shared-phone", database.PlatformAndroid))

	require.NoError(t, repo.Upsert(ctx, viewer.ID, "shared-phone", database.PlatformAndroid))

	tokens, err := repo.AdminTokens(ctx)
	require.NoError(t, err)
	assert.Empty(t, tokens, "the phone now belongs to the viewer, so admins no longer get pushes on it")
	assert.EqualValues(t, 1, count(t, "push_tokens"))
}

func TestDeleteTokensRemovesInvalidOnes(t *testing.T) {
	reset(t)
	admin := seedUser(t, "admin@simon.co", database.UserRoleAdmin)
	repo := repository.NewPushTokenRepository(db)
	require.NoError(t, repo.Upsert(ctx, admin.ID, "valid", database.PlatformAndroid))
	require.NoError(t, repo.Upsert(ctx, admin.ID, "invalid", database.PlatformAndroid))

	require.NoError(t, repo.DeleteTokens(ctx, []string{"invalid"}))

	tokens, err := repo.AdminTokens(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"valid"}, tokens)
}
