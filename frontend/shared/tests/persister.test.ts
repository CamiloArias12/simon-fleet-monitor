// Tests for the state persister.

import { describe, expect, it, vi } from 'vitest';
import { createFleetStore, createStatePersister } from '../src';
import { createMemoryStorage } from './helpers';

describe('StatePersister', () => {
  it('saves after changes (debounced) and restores on the next start', async () => {
    vi.useFakeTimers();
    const { storage, data } = createMemoryStorage();
    const store = createFleetStore();
    const persister = createStatePersister(store, storage, 1000);
    persister.start();

    store.dispatch({ type: 'snapshot/loaded', vehicles: [], alerts: null, at: '2026-11-27T20:00:00Z' });
    store.dispatch({ type: 'snapshot/loaded', vehicles: [], alerts: null, at: '2026-11-27T20:00:01Z' });
    expect(data.size).toBe(0);
    await vi.advanceTimersByTimeAsync(1000);
    expect(data.size).toBe(1);
    persister.stop();
    vi.useRealTimers();

    const restored = createFleetStore();
    await createStatePersister(restored, storage).restore();
    expect(restored.getState().lastSyncedAt).toBe('2026-11-27T20:00:01Z');
  });

  it('ignores a corrupt or incompatible cache', async () => {
    const { storage, data } = createMemoryStorage();
    data.set('fleet:state', '{not json');
    const store = createFleetStore();

    await createStatePersister(store, storage).restore();

    expect(store.getState().vehicles).toEqual([]);
  });
});
