// Fleet store: applies actions through the reducer and notifies subscribers (useSyncExternalStore).

import type { FleetAction, FleetState } from '../types/state';
import { fleetReducer, initialState } from './reducer';

export type FleetStore = ReturnType<typeof createFleetStore>;

export function createFleetStore(initial: FleetState = initialState) {
  let state = initial;
  const listeners = new Set<() => void>();

  return {
    getState: (): FleetState => state,

    dispatch(action: FleetAction): void {
      const next = fleetReducer(state, action);
      if (next === state) return;
      state = next;
      for (const listener of listeners) listener();
    },

    subscribe(listener: () => void): () => void {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
