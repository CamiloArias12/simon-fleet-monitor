// What each platform implements (storage, network, realtime, session).

import type { FleetEvent, Session } from './api';
import type { SocketStatus } from './state';

export type KeyValueStorage = {
  getItem(key: string): Promise<string | null>;
  setItem(key: string, value: string): Promise<void>;
  removeItem(key: string): Promise<void>;
}

export type SessionStorage = {
  get(): Promise<Session | null>;
  set(session: Session): Promise<void>;
  clear(): Promise<void>;
}

export type NetworkMonitor = {
  isOnline(): boolean;
  subscribe(listener: (online: boolean) => void): () => void;
}

export type TokenProvider = () => string | null | Promise<string | null>;

export type RealtimeHandlers = {
  onEvent: (event: FleetEvent) => void;
  onStatusChange: (status: SocketStatus) => void;
  onReconnect: () => void;
}

export type RealtimeSource = {
  connect(handlers: RealtimeHandlers): void;
  close(): void;
}
