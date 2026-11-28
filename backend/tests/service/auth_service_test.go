// Tests for login: an unknown email fails exactly like a wrong password.

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func newSigner(t *testing.T) *security.Signer {
	t.Helper()
	s, err := security.NewSigner([]byte("0123456789abcdef0123456789abcdef"), "test", time.Hour)
	require.NoError(t, err)
	return s
}

func newUser(t *testing.T, password string, role database.UserRole) *database.User {
	t.Helper()
	hash, err := security.HashPassword(password)
	require.NoError(t, err)
	return &database.User{
		ID: uuid.Must(uuid.NewV7()), Name: "Ana", Email: "ana@simon.co",
		PasswordHash: hash, Role: role,
	}
}

func newAuthService(t *testing.T, users service.UserStore, signer *security.Signer) *service.AuthService {
	t.Helper()
	svc, err := service.NewAuthService(users, signer)
	require.NoError(t, err)
	return svc
}

func TestLoginSuccessIssuesValidToken(t *testing.T) {
	signer := newSigner(t)
	user := newUser(t, "Secret123!", database.UserRoleAdmin)
	users := &mocks.UserStore{}
	users.On("FindByEmail", ctx, "ana@simon.co").Return(user, nil)

	res, err := newAuthService(t, users, signer).Login(ctx, "ana@simon.co", "Secret123!")

	require.NoError(t, err)
	assert.Equal(t, user.ID, res.User.ID)
	assert.Equal(t, "admin", res.User.Role)
	assert.WithinDuration(t, time.Now().Add(time.Hour), res.ExpiresAt, 5*time.Second)

	claims, err := signer.Verify(res.Token)
	require.NoError(t, err)
	assert.Equal(t, user.ID.String(), claims.Subject)
	assert.Equal(t, security.RoleAdmin, claims.Role)
	users.AssertExpectations(t)
}

func TestLoginNormalizesEmail(t *testing.T) {
	user := newUser(t, "Secret123!", database.UserRoleViewer)
	users := &mocks.UserStore{}
	users.On("FindByEmail", ctx, "ana@simon.co").Return(user, nil)

	_, err := newAuthService(t, users, newSigner(t)).Login(ctx, "  Ana@Simon.CO ", "Secret123!")

	require.NoError(t, err)
	users.AssertExpectations(t)
}

func TestLoginWrongPassword(t *testing.T) {
	users := &mocks.UserStore{}
	users.On("FindByEmail", ctx, "ana@simon.co").Return(newUser(t, "Secret123!", database.UserRoleAdmin), nil)

	_, err := newAuthService(t, users, newSigner(t)).Login(ctx, "ana@simon.co", "wrong")

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestLoginUnknownEmailReturnsSameError(t *testing.T) {
	users := &mocks.UserStore{}
	users.On("FindByEmail", ctx, "nobody@simon.co").Return(nil, database.ErrNotFound)

	_, err := newAuthService(t, users, newSigner(t)).Login(ctx, "nobody@simon.co", "whatever")

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestLoginStorageErrorIsNotHidden(t *testing.T) {
	dbErr := errors.New("connection refused")
	users := &mocks.UserStore{}
	users.On("FindByEmail", ctx, mock.Anything).Return(nil, dbErr)

	_, err := newAuthService(t, users, newSigner(t)).Login(ctx, "ana@simon.co", "x")

	assert.ErrorIs(t, err, dbErr)
	assert.NotErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestMe(t *testing.T) {
	user := newUser(t, "x", database.UserRoleViewer)
	users := &mocks.UserStore{}
	users.On("FindByID", ctx, user.ID).Return(user, nil)

	res, err := newAuthService(t, users, newSigner(t)).Me(ctx, user.ID)

	require.NoError(t, err)
	assert.Equal(t, "ana@simon.co", res.Email)
	assert.Equal(t, "viewer", res.Role)
}

func TestMeUserDeleted(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	users := &mocks.UserStore{}
	users.On("FindByID", ctx, id).Return(nil, database.ErrNotFound)

	_, err := newAuthService(t, users, newSigner(t)).Me(ctx, id)

	assert.ErrorIs(t, err, service.ErrUserNotFound)
}
