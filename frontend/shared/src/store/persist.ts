// Saves the store to disk and restores it on startup. Debounced: live updates arrive every 2 s.

import type { KeyValueStorage } from '../types/platform';
import type { FleetState } from '../types/state';
import type { FleetStore } from './store';

const SCHEMA_VERSION = 2;
const STORAGE_KEY = 'fleet:state';

export type StatePersister = ReturnType<typeof createStatePersister>;

export function createStatePersister(store: FleetStore, storage: KeyValueStorage, debounceMs = 1000) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let unsubscribe: (() => void) | null = null;

  const save = () => storage.setItem(STORAGE_KEY, JSON.stringify({ version: SCHEMA_VERSION, state: store.getState() }));

  return {
    async restore(): Promise<void> {
      const saved = await storage.getItem(STORAGE_KEY);
      if (!saved) return;
      try {
        const parsed = JSON.parse(saved) as { version: number; state: FleetState };
        if (parsed.version === SCHEMA_VERSION) store.dispatch({ type: 'state/hydrated', state: parsed.state });
      } catch {
      }
    },

    start(): void {
      unsubscribe = store.subscribe(() => {
        clearTimeout(timer);
        timer = setTimeout(() => void save(), debounceMs);
      });
    },

    stop(): void {
      unsubscribe?.();
      unsubscribe = null;
      clearTimeout(timer);
    },

    clear: () => storage.removeItem(STORAGE_KEY),
  };
}
