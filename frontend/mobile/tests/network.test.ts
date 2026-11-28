// Tests for the NetInfo monitor, with NetInfo replaced by a fake.

import { describe, expect, it, vi } from 'vitest';

const handlers = new Set<(state: { isConnected: boolean | null; isInternetReachable: boolean | null }) => void>();
vi.mock('@react-native-community/netinfo', () => ({
  default: {
    addEventListener: (h: never) => {
      handlers.add(h);
      return () => handlers.delete(h);
    },
  },
}));

const emit = (isConnected: boolean | null, isInternetReachable: boolean | null) => {
  for (const h of handlers) h({ isConnected, isInternetReachable });
};

const { createNetInfoMonitor } = await import('../lib/platform/network');

describe('createNetInfoMonitor', () => {
  it('reports changes once, to every subscriber', () => {
    const monitor = createNetInfoMonitor();
    const a = vi.fn();
    const b = vi.fn();
    monitor.subscribe(a);
    monitor.subscribe(b);

    emit(false, false);
    emit(false, false);
    emit(true, true);

    expect(a.mock.calls).toEqual([[false], [true]]);
    expect(b.mock.calls).toEqual([[false], [true]]);
    expect(monitor.isOnline()).toBe(true);
  });

  it('"unknown" reachability (null) counts as online', () => {
    const monitor = createNetInfoMonitor();
    const listener = vi.fn();
    monitor.subscribe(listener);

    emit(true, null);

    expect(listener).not.toHaveBeenCalled();
    expect(monitor.isOnline()).toBe(true);
  });
});
