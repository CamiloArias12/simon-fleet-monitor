// Test doubles: in-memory storage and a controllable network.

import type { KeyValueStorage, NetworkMonitor } from '../src';

export function createMemoryStorage() {
  const data = new Map<string, string>();
  const storage: KeyValueStorage = {
    getItem: async (key) => data.get(key) ?? null,
    setItem: async (key, value) => { data.set(key, value); },
    removeItem: async (key) => { data.delete(key); },
  };
  return { storage, data };
}

export function createFakeNetwork(initiallyOnline: boolean) {
  let online = initiallyOnline;
  const listeners = new Set<(online: boolean) => void>();
  const network: NetworkMonitor = {
    isOnline: () => online,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => { listeners.delete(listener); };
    },
  };
  return {
    network,
    set(value: boolean) {
      online = value;
      for (const l of listeners) l(value);
    },
  };
}
