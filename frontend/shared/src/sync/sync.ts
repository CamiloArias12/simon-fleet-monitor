// Sync engine: the single place that decides when to sync. Resyncs on reconnect because events sent while
// realtime was down are lost. The only write (ack) is idempotent, so there are no conflicts.

import { isNetworkError } from '../api/errors';
import { becameCritical, historyKey } from '../store/selectors';
import type { HistoryQuery } from '../types/api';
import type { FleetSyncOptions } from '../types/options';
import type { OutboxItem, SyncStatus } from '../types/state';

export type FleetSync = ReturnType<typeof createFleetSync>;

const STALE_MS = 10_000;

export function createFleetSync(opts: FleetSyncOptions) {
  const { store, outbox, network, realtime } = opts;
  let status: SyncStatus = { online: network.isOnline(), socket: 'connecting', pending: outbox.size(), syncing: false };
  const listeners = new Set<() => void>();
  let cleanups: Array<() => void> = [];
  let everOpen = false;

  function isStale(): boolean {
    const { lastSyncedAt } = store.getState();
    return !lastSyncedAt || Date.now() - Date.parse(lastSyncedAt) > STALE_MS;
  }

  function setStatus(patch: Partial<SyncStatus>): void {
    const next = { ...status, ...patch };
    const changed = (Object.keys(patch) as Array<keyof SyncStatus>).some((k) => next[k] !== status[k]);
    if (!changed) return;
    status = next;
    for (const listener of listeners) listener();
  }

  async function send(item: OutboxItem): Promise<void> {
    switch (item.kind) {
      case 'acknowledgeAlert': {
        const alert = await opts.acknowledgeAlert(item.alertId);
        store.dispatch({ type: 'event/received', event: { type: 'alert.updated', data: alert } });
        return;
      }
    }
  }

  async function flush(): Promise<void> {
    if (!network.isOnline()) return;
    await outbox.flush(send);
  }

  async function refresh(): Promise<void> {
    if (!network.isOnline()) return;
    setStatus({ syncing: true });
    try {
      await opts.refresh();
    } catch (err) {
      if (!isNetworkError(err)) throw err;
    } finally {
      setStatus({ syncing: false });
    }
  }

  async function resync(): Promise<void> {
    await flush();
    await refresh();
  }

  function inBackground(task: () => Promise<void>): void {
    task().catch(() => {});
  }

  return {
    store,
    refresh,
    resync,

    start(): void {
      for (const item of outbox.list()) {
        store.dispatch({ type: 'alert/acknowledgedLocally', alertId: item.alertId, at: item.createdAt });
      }
      setStatus({ pending: outbox.size() });
      cleanups.push(
        network.subscribe((online) => {
          setStatus({ online });
          if (online) inBackground(resync);
        }),
        outbox.subscribe(() => setStatus({ pending: outbox.size() })),
      );
      realtime.connect({
        onStatusChange: (socket) => {
          setStatus({ socket });
          if (socket !== 'open' || everOpen) return;
          everOpen = true;
          if (isStale()) inBackground(resync);
          else if (outbox.size() > 0) inBackground(flush);
        },
        onReconnect: () => inBackground(resync),
        onEvent: (event) => {
          const previous = event.type === 'alert.updated'
            ? store.getState().alerts.find((a) => a.id === event.data.id)
            : undefined;
          store.dispatch({ type: 'event/received', event });
          if (event.type === 'alert.created' || (event.type === 'alert.updated' && becameCritical(previous, event.data))) {
            opts.onAlert?.(event.data);
          }
        },
      });
      inBackground(opts.refreshOnStart === false ? flush : resync);
    },

    stop(): void {
      realtime.close();
      for (const cleanup of cleanups) cleanup();
      cleanups = [];
    },

    async acknowledgeAlert(alertId: string): Promise<void> {
      const at = new Date().toISOString();
      store.dispatch({ type: 'alert/acknowledgedLocally', alertId, at });
      await outbox.add({ id: `ack:${alertId}`, kind: 'acknowledgeAlert', alertId, createdAt: at });
      await flush();
    },

    async loadHistory(vehicleId: string, q: HistoryQuery, key = historyKey(vehicleId, q)): Promise<void> {
      if (!opts.loadHistory || !network.isOnline()) return;
      try {
        const data = await opts.loadHistory(vehicleId, q);
        store.dispatch({ type: 'history/loaded', key, data, at: new Date().toISOString() });
      } catch (err) {
        if (!isNetworkError(err)) throw err;
      }
    },

    getStatus: (): SyncStatus => status,

    subscribeStatus(listener: () => void): () => void {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
