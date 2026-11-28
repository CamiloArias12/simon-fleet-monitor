// Tests for the last-seen buffer: many touches become one write and newer values win.

package service

import (
	"errors"
	"testing"
	"time"

	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLastSeenTrackerKeepsNewestAndFlushesOnce(t *testing.T) {
	a, b := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	store := &mocks.LastSeenStore{}
	store.On("UpdateLastSeen", mock.Anything, map[uuid.UUID]time.Time{a: t0.Add(2 * time.Minute), b: t0}).Return(nil).Once()
	tracker := service.NewLastSeenTracker(store)

	tracker.Touch(a, t0.Add(2*time.Minute))
	tracker.Touch(a, t0)
	tracker.Touch(b, t0)

	assert.NoError(t, tracker.Flush(ctx))
	store.AssertExpectations(t)
}

func TestLastSeenTrackerRetriesFailedFlush(t *testing.T) {
	a := uuid.Must(uuid.NewV7())
	store := &mocks.LastSeenStore{}
	store.On("UpdateLastSeen", mock.Anything, map[uuid.UUID]time.Time{a: t0}).Return(errors.New("db down")).Once()
	store.On("UpdateLastSeen", mock.Anything, map[uuid.UUID]time.Time{a: t0.Add(time.Minute)}).Return(nil).Once()
	tracker := service.NewLastSeenTracker(store)

	tracker.Touch(a, t0)
	assert.Error(t, tracker.Flush(ctx))

	tracker.Touch(a, t0.Add(time.Minute))
	assert.NoError(t, tracker.Flush(ctx))
	store.AssertExpectations(t)
}
