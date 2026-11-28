// Tests for the browser platform adapters (IndexedDB storage, network monitor).
import 'fake-indexeddb/auto';
import { describe, expect, it, vi } from 'vitest';
import { createBrowserNetworkMonitor } from '../lib/platform/network';
import { createIndexedDbStorage } from '../lib/platform/indexeddb';

describe('createIndexedDbStorage', () => {
  it('stores, reads and deletes values', async () => {
    const storage = createIndexedDbStorage('test-db-1');

    expect(await storage.getItem('k')).toBeNull();
    await storage.setItem('k', 'v1');
    await storage.setItem('k', 'v2');
    expect(await storage.getItem('k')).toBe('v2');
    await storage.removeItem('k');
    expect(await storage.getItem('k')).toBeNull();
  });

  it('data survives a new connection (page reload)', async () => {
    await createIndexedDbStorage('test-db-2').setItem('fleet:state', '{"v":1}');

    expect(await createIndexedDbStorage('test-db-2').getItem('fleet:state')).toBe('{"v":1}');
  });
});

describe('createBrowserNetworkMonitor', () => {
  it('reports online/offline events', () => {
    const monitor = createBrowserNetworkMonitor();
    const listener = vi.fn();
    const unsubscribe = monitor.subscribe(listener);

    window.dispatchEvent(new Event('offline'));
    window.dispatchEvent(new Event('online'));
    unsubscribe();
    window.dispatchEvent(new Event('offline'));

    expect(listener.mock.calls).toEqual([[false], [true]]);
  });
});
