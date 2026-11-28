// Store and sync engine of the logged-in user (SQLite cache, REST + WebSocket, outbox).
// onAlert goes through useEffectEvent so a new callback never rebuilds the engine.

import {
  createApiBackend,
  createFleetSocket,
  createFleetStore,
  createFleetSync,
  createOutbox,
  createStatePersister,
  type Alert,
  type ApiClient,
  type FleetStore,
  type FleetSync,
  type Session,
} from '@simon/shared';
import { useEffect, useEffectEvent, useState } from 'react';
import { config } from '../config';
import { createNetInfoMonitor } from '../platform/network';
import { createSqliteStorage } from '../platform/sqlite-storage';

export function useFleetEngine(
  session: Session,
  api: ApiClient,
  onAlert: (alert: Alert) => void,
): { store: FleetStore; sync: FleetSync | null } {
  const [store] = useState(() => createFleetStore());
  const [sync, setSync] = useState<FleetSync | null>(null);
  const notifyAlert = useEffectEvent((alert: Alert) => onAlert(alert));

  const { token } = session;
  const isAdmin = session.user.role === 'admin';

  useEffect(() => {
    let cancelled = false;
    let stop: (() => void) | undefined;

    void (async () => {
      const storage = createSqliteStorage();
      const persister = createStatePersister(store, storage);
      const outbox = createOutbox(storage);
      await Promise.all([persister.restore(), outbox.load()]);
      if (cancelled) return;

      const engine = createFleetSync({
        store,
        outbox,
        network: createNetInfoMonitor(),
        realtime: createFleetSocket({ url: config.wsUrl, getToken: () => token }),
        ...createApiBackend(api, store, isAdmin),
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
  }, [store, api, token, isAdmin]);

  return { store, sync };
}
