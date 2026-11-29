// React bindings for the fleet store and sync engine; `sync` is null until the app starts on the device.

import { createContext, useContext, useEffect, useEffectEvent, useMemo, useSyncExternalStore, type ReactNode } from 'react';
import { fuelLevel, type FuelLevel } from '../format';
import { historyKey, selectPendingAlerts } from '../store/selectors';
import type { FleetStore } from '../store/store';
import type { FleetSync } from '../sync/sync';
import type { HistoryQuery, Vehicle } from '../types/api';
import type { FleetState, SyncStatus } from '../types/state';

type FleetContextValue = { store: FleetStore; sync: FleetSync | null; isAdmin: boolean };

const FleetContext = createContext<FleetContextValue | null>(null);

export function FleetProvider({ store, sync, isAdmin, children }: FleetContextValue & { children: ReactNode }) {
  const value = useMemo(() => ({ store, sync, isAdmin }), [store, sync, isAdmin]);
  return <FleetContext.Provider value={value}>{children}</FleetContext.Provider>;
}

function useFleetContext(): FleetContextValue {
  const value = useContext(FleetContext);
  if (!value) throw new Error('Fleet hooks must be used inside <FleetProvider>');
  return value;
}

export function useFleetStore(): FleetStore {
  return useFleetContext().store;
}

export function useFleetSync(): FleetSync | null {
  return useFleetContext().sync;
}

export function useIsAdmin(): boolean {
  return useFleetContext().isAdmin;
}

export function useFuelLevel(): (v: Vehicle) => FuelLevel {
  const isAdmin = useIsAdmin();
  return useMemo(() => (v: Vehicle) => fuelLevel(v, isAdmin), [isAdmin]);
}

export function useFleetState(): FleetState {
  const store = useFleetStore();
  return useSyncExternalStore(store.subscribe, store.getState, store.getState);
}

export function useVehicles() {
  return useFleetState().vehicles;
}

export function useVehicle(id: string) {
  const vehicles = useVehicles();
  return useMemo(() => vehicles.find((v) => v.id === id), [vehicles, id]);
}

export function usePendingAlerts() {
  const alerts = useFleetState().alerts;
  return useMemo(() => selectPendingAlerts(alerts), [alerts]);
}

const STARTING: SyncStatus = { online: true, socket: 'connecting', pending: 0, syncing: false };
const noSubscription = () => () => {};
const startingStatus = () => STARTING;

export function useSyncStatus(): SyncStatus {
  const sync = useFleetSync();
  return useSyncExternalStore(
    sync?.subscribeStatus ?? noSubscription,
    sync?.getStatus ?? startingStatus,
    sync?.getStatus ?? startingStatus,
  );
}

export function useHistory(vehicleId: string, q: HistoryQuery, cacheKey = historyKey(vehicleId, q)) {
  const sync = useFleetSync();
  const entry = useFleetState().history[cacheKey];
  const load = useEffectEvent(() => sync?.loadHistory(vehicleId, q, cacheKey));

  useEffect(() => {
    void load();
  }, [cacheKey, sync]);

  return { data: entry?.data, fetchedAt: entry?.fetchedAt };
}
