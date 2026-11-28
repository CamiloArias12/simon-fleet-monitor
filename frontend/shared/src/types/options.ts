// Options of the shared create…() functions.

import type { Outbox } from '../offline/outbox';
import type { FleetStore } from '../store/store';
import type { Alert, History, HistoryQuery } from './api';
import type { NetworkMonitor, RealtimeSource, TokenProvider } from './platform';

export type ApiClientOptions = {
  baseUrl: string;
  getToken: TokenProvider;
  onUnauthorized?: () => void;
  fetch?: typeof fetch;
}

export type FleetSocketOptions = {
  url: string;
  getToken: TokenProvider;
  WebSocketImpl?: typeof WebSocket;
}

export type FleetSyncOptions = {
  store: FleetStore;
  outbox: Outbox;
  network: NetworkMonitor;
  realtime: RealtimeSource;
  refresh: () => Promise<void>;
  acknowledgeAlert: (alertId: string) => Promise<Alert>;
  loadHistory?: (vehicleId: string, q: HistoryQuery) => Promise<History>;
  refreshOnStart?: boolean;
  onAlert?: (alert: Alert) => void;
}
