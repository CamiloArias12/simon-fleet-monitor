//go:build integration

// AlertRepository against PostgreSQL: the partial unique index allows one active alert per vehicle, and storage
// errors are translated to the database package errors.

package integration

import (
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAlert(vehicleID uuid.UUID, createdAt time.Time) *database.Alert {
	return &database.Alert{
		VehicleID: vehicleID, Type: database.AlertTypeLowFuel, Severity: database.AlertSeverityWarning,
		Status: database.AlertStatusOpen, Message: "test", AutonomyMinutes: 40, CreatedAt: createdAt,
	}
}

func TestOnlyOneActiveAlertPerVehicle(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	repo := repository.NewAlertRepository(db)

	require.NoError(t, repo.Create(ctx, newAlert(v.ID, t0)))
	err := repo.Create(ctx, newAlert(v.ID, t0.Add(time.Minute)))

	assert.ErrorIs(t, err, database.ErrAlreadyExists)
	assert.EqualValues(t, 1, count(t, "alerts"))
}

func TestANewAlertCanOpenOnceThePreviousIsResolved(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	repo := repository.NewAlertRepository(db)
	first := newAlert(v.ID, t0)
	require.NoError(t, repo.Create(ctx, first))

	resolvedAt := t0.Add(10 * time.Minute)
	first.Status, first.ResolvedAt = database.AlertStatusResolved, &resolvedAt
	require.NoError(t, repo.Save(ctx, first))
	second := newAlert(v.ID, t0.Add(20*time.Minute))
	require.NoError(t, repo.Create(ctx, second))

	active, err := repo.FindActive(ctx, v.ID, database.AlertTypeLowFuel)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, second.ID, active.ID)
}

func TestAcknowledgingWithAMissingUserIsMissingRef(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	repo := repository.NewAlertRepository(db)
	alert := newAlert(v.ID, t0)
	require.NoError(t, repo.Create(ctx, alert))

	ghost := uuid.Must(uuid.NewV7())
	ackAt := t0.Add(time.Minute)
	alert.Status, alert.AcknowledgedAt, alert.AcknowledgedBy = database.AlertStatusAcknowledged, &ackAt, &ghost

	assert.ErrorIs(t, repo.Save(ctx, alert), database.ErrMissingRef)
}

func TestListFiltersByStatusNewestFirst(t *testing.T) {
	reset(t)
	repo := repository.NewAlertRepository(db)
	for i, plate := range []string{"AAA111", "BBB222", "CCC333"} {
		v := seedVehicle(t, plate, plate)
		a := newAlert(v.ID, t0.Add(time.Duration(i)*time.Minute))
		if i == 1 {
			a.Status = database.AlertStatusResolved
		}
		require.NoError(t, repo.Create(ctx, a))
	}

	open, err := repo.List(ctx, []database.AlertStatus{database.AlertStatusOpen}, 10)

	require.NoError(t, err)
	require.Len(t, open, 2)
	assert.True(t, open[0].CreatedAt.After(open[1].CreatedAt), "newest first")
}

func TestFindByIDNotFound(t *testing.T) {
	reset(t)
	_, err := repository.NewAlertRepository(db).FindByID(ctx, uuid.Must(uuid.NewV7()))
	assert.ErrorIs(t, err, database.ErrNotFound)
}
