// Client-side state shapes: store, sync status and outbox.

import type { Alert, FleetEvent, History, Vehicle } from './api';

export type FleetState = {
  vehicles: Vehicle[];
  alerts: Alert[];
  history: Record<string, HistoryEntry>;
  lastSyncedAt?: string;
}

export type HistoryEntry = {
  data: History;
  fetchedAt: string;
}

export type FleetAction =
  | { type: 'snapshot/loaded'; vehicles: Vehicle[]; alerts: Alert[] | null; at: string }
  | { type: 'history/loaded'; key: string; data: History; at: string }
  | { type: 'event/received'; event: FleetEvent }
  | { type: 'alert/acknowledgedLocally'; alertId: string; at: string }
  | { type: 'state/hydrated'; state: FleetState }
  | { type: 'state/reset' };

export type SocketStatus = 'connecting' | 'open' | 'closed';

export type SyncStatus = {
  online: boolean;
  socket: SocketStatus;
  pending: number;
  syncing: boolean;
}

export type OutboxItem = {
  id: string;
  kind: 'acknowledgeAlert';
  alertId: string;
  createdAt: string;
  attempts: number;
}

export type FlushResult = {
  sent: number;
  dropped: number;
  remaining: number;
}
