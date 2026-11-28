// Store and sync engine of the logged-in user. The store is created while rendering with the
// server data (so the HTML shows the fleet); the engine needs the browser and starts after mount.
import {
  claimOfflineData,
  createFleetStore,
  createFleetSync,
  createOutbox,
  createStatePersister,
  fleetReducer,
  initialState,
  type Alert,
  type FleetStore,
  type FleetSync,
  type User,
} from '@simon/shared';
import { useRouter } from 'next/navigation';
import { useEffect, useEffectEvent, useState } from 'react';
import type { FleetSnapshot } from '../server/fleet';
import { createIndexedDbStorage } from '../platform/indexeddb';
import { createEventSourceRealtime } from '../platform/event-source';
import { createBrowserNetworkMonitor } from '../platform/network';
import { acknowledgeAlertViaServer } from './next-backend';

export function useFleetBootstrap(
  user: User,
  snapshot: FleetSnapshot | null,
  onAlert: (alert: Alert) => void,
): { store: FleetStore; sync: FleetSync | null } {
  const router = useRouter();
  const [store] = useState(() =>
    createFleetStore(snapshot ? fleetReducer(initialState, { type: 'snapshot/loaded', ...snapshot }) : initialState),
  );
  const [sync, setSync] = useState<FleetSync | null>(null);
  const notifyAlert = useEffectEvent((alert: Alert) => onAlert(alert));
  const refreshServerData = useEffectEvent(() => router.refresh());

  useEffect(() => {
    let cancelled = false;
    let stop: (() => void) | undefined;

    void (async () => {
      const storage = createIndexedDbStorage();
      await claimOfflineData(storage, user.id);
      const persister = createStatePersister(store, storage);
      const outbox = createOutbox(storage);
      await Promise.all([persister.restore(), outbox.load()]);
      if (cancelled) return;

      const engine = createFleetSync({
        store,
        outbox,
        network: createBrowserNetworkMonitor(),
        realtime: createEventSourceRealtime(),
        refresh: async () => refreshServerData(),
        acknowledgeAlert: acknowledgeAlertViaServer,
        refreshOnStart: false,
        onAlert: notifyAlert,
      });
      persister.start();
      engine.start();
      stop = () => {
        engine.stop();
        persister.stop();
      };
      setSync(engine);
    })();

    return () => {
      cancelled = true;
      stop?.();
      setSync(null);
    };
  }, [store, user.id]);

  useEffect(() => {
    if (snapshot) store.dispatch({ type: 'snapshot/loaded', ...snapshot });
  }, [store, snapshot]);

  return { store, sync };
}
