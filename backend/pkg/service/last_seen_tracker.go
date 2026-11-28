// Buffers each device's last_seen_at in memory and flushes it once a minute: writing it per reading would lock and
// bloat the row.

package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type LastSeenTracker struct {
	store LastSeenStore

	mu      sync.Mutex
	pending map[uuid.UUID]time.Time
}

func NewLastSeenTracker(store LastSeenStore) *LastSeenTracker {
	return &LastSeenTracker{store: store, pending: make(map[uuid.UUID]time.Time)}
}

func (t *LastSeenTracker) Touch(deviceID uuid.UUID, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.keepNewest(deviceID, at)
}

func (t *LastSeenTracker) Flush(ctx context.Context) error {
	t.mu.Lock()
	batch := t.pending
	t.pending = make(map[uuid.UUID]time.Time)
	t.mu.Unlock()

	if err := t.store.UpdateLastSeen(ctx, batch); err != nil {
		t.mu.Lock()
		for id, at := range batch {
			t.keepNewest(id, at)
		}
		t.mu.Unlock()
		return err
	}
	return nil
}

func (t *LastSeenTracker) keepNewest(id uuid.UUID, at time.Time) {
	if at.After(t.pending[id]) {
		t.pending[id] = at
	}
}
