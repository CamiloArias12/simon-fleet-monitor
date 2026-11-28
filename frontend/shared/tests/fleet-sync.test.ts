// Tests for the sync engine with a fake network and a realtime source that never connects.

import { describe, expect, it, vi } from 'vitest';
import { createApiBackend, createApiClient, createFleetStore, createFleetSync, createOutbox, networkError, type Alert, type RealtimeSource } from '../src';
import { createFakeNetwork, createMemoryStorage } from './helpers';

const alert: Alert = {
  id: 'a1', vehicleId: 'v1', type: 'low_fuel', severity: 'warning', status: 'open', message: '',
  autonomyMinutes: 40, consumptionLph: 12, fuelLiters: 8, createdAt: '2026-11-27T20:00:00Z',
};

const silentRealtime: RealtimeSource = { connect() {}, close() {} };

function setup(online: boolean, isAdmin = true) {
  const api = createApiClient({ baseUrl: 'http://api', getToken: () => 'tok' });
  const fake = createFakeNetwork(online);
  const network = fake.network;
  const store = createFleetStore();
  store.dispatch({ type: 'snapshot/loaded', vehicles: [], alerts: [alert], at: '2026-11-27T20:00:00Z' });
  const outbox = createOutbox(createMemoryStorage().storage);
  const sync = createFleetSync({
    store, outbox, network, realtime: silentRealtime, ...createApiBackend(api, store, isAdmin),
  });
  return { api, network, fake, store, outbox, sync };
}

describe('FleetSync offline flow', () => {
  it('acknowledging offline updates the screen and queues the request', async () => {
    const { api, store, outbox, sync } = setup(false);
    const ack = vi.spyOn(api, 'acknowledgeAlert');

    await sync.acknowledgeAlert('a1');

    expect(store.getState().alerts[0]?.status).toBe('acknowledged');
    expect(outbox.size()).toBe(1);
    expect(ack).not.toHaveBeenCalled();
  });

  it('when the connection comes back, the queue is sent and data refreshed', async () => {
    const { api, fake, outbox, sync } = setup(false);
    const ack = vi.spyOn(api, 'acknowledgeAlert').mockResolvedValue({ ...alert, status: 'acknowledged' });
    const vehicles = vi.spyOn(api, 'vehicles').mockResolvedValue([]);
    vi.spyOn(api, 'alerts').mockResolvedValue([]);
    await sync.acknowledgeAlert('a1');

    sync.start();
    fake.set(true);
    await vi.waitFor(() => expect(outbox.size()).toBe(0));

    expect(ack).toHaveBeenCalledWith('a1');
    expect(vehicles).toHaveBeenCalled();
    sync.stop();
  });

  it('pending actions are sent when realtime comes back, even without an online event', async () => {
    const { api, store, outbox, network } = setup(true);
    let handlers: Parameters<RealtimeSource['connect']>[0] | undefined;
    const realtime: RealtimeSource = { connect: (h) => { handlers = h; }, close() {} };
    const ack = vi.spyOn(api, 'acknowledgeAlert').mockRejectedValueOnce(networkError(null))
      .mockResolvedValue({ ...alert, status: 'acknowledged' });
    const sync = createFleetSync({ store, outbox, network, realtime, ...createApiBackend(api, store, true), refreshOnStart: false });

    sync.start();
    await sync.acknowledgeAlert('a1');
    expect(outbox.size()).toBe(1);

    handlers?.onStatusChange('open');
    await vi.waitFor(() => expect(outbox.size()).toBe(0));
    expect(ack).toHaveBeenCalledTimes(2);
    sync.stop();
  });

  it('a page opened from the offline cache refreshes when realtime first connects', async () => {
    const { api, store, outbox, network } = setup(true);
    let handlers: Parameters<RealtimeSource['connect']>[0] | undefined;
    const realtime: RealtimeSource = { connect: (h) => { handlers = h; }, close() {} };
    const refresh = vi.fn(async () => {});
    const sync = createFleetSync({ store, outbox, network, realtime, ...createApiBackend(api, store, true), refresh, refreshOnStart: false });

    sync.start();
    expect(refresh).not.toHaveBeenCalled();
    handlers?.onStatusChange('open');
    await vi.waitFor(() => expect(refresh).toHaveBeenCalledTimes(1));
    sync.stop();
  });

  it('fresh server data is not refreshed again when realtime first connects', async () => {
    const { api, store, outbox, network } = setup(true);
    store.dispatch({ type: 'snapshot/loaded', vehicles: [], alerts: [alert], at: new Date().toISOString() });
    let handlers: Parameters<RealtimeSource['connect']>[0] | undefined;
    const realtime: RealtimeSource = { connect: (h) => { handlers = h; }, close() {} };
    const refresh = vi.fn(async () => {});
    const sync = createFleetSync({ store, outbox, network, realtime, ...createApiBackend(api, store, true), refresh, refreshOnStart: false });

    sync.start();
    handlers?.onStatusChange('open');
    await Promise.resolve();
    expect(refresh).not.toHaveBeenCalled();
    sync.stop();
  });

  it('refresh keeps the cached state when the network fails', async () => {
    const { api, store, sync } = setup(true);
    vi.spyOn(api, 'vehicles').mockRejectedValue(networkError(null));
    vi.spyOn(api, 'alerts').mockRejectedValue(networkError(null));

    await sync.refresh();

    expect(store.getState().alerts).toHaveLength(1);
  });

  it('viewers never load alerts', async () => {
    const { api, sync } = setup(true, false);
    vi.spyOn(api, 'vehicles').mockResolvedValue([]);
    const alerts = vi.spyOn(api, 'alerts');

    await sync.refresh();

    expect(alerts).not.toHaveBeenCalled();
  });
});

describe('FleetSync alert notifications', () => {
  function setupRealtime() {
    let handlers: Parameters<RealtimeSource['connect']>[0] | undefined;
    const realtime: RealtimeSource = { connect(h) { handlers = h; }, close() {} };
    const api = createApiClient({ baseUrl: 'http://api', getToken: () => 'tok' });
    const store = createFleetStore();
    store.dispatch({ type: 'snapshot/loaded', vehicles: [], alerts: [alert], at: new Date().toISOString() });
    const onAlert = vi.fn();
    const sync = createFleetSync({
      store, outbox: createOutbox(createMemoryStorage().storage), network: createFakeNetwork(true).network,
      realtime, ...createApiBackend(api, store, true), onAlert, refreshOnStart: false,
    });
    sync.start();
    return { onAlert, emit: (event: Parameters<NonNullable<typeof handlers>['onEvent']>[0]) => handlers?.onEvent(event) };
  }

  it('notifies a new alert', () => {
    const { onAlert, emit } = setupRealtime();
    emit({ type: 'alert.created', data: { ...alert, id: 'a2' } });
    expect(onAlert).toHaveBeenCalledOnce();
  });

  it('notifies again when an alert escalates to critical, but not on later updates', () => {
    const { onAlert, emit } = setupRealtime();
    const critical = { ...alert, severity: 'critical' as const, autonomyMinutes: 12 };

    emit({ type: 'alert.updated', data: critical });
    emit({ type: 'alert.updated', data: { ...critical, autonomyMinutes: 10 } });
    emit({ type: 'alert.updated', data: { ...critical, status: 'acknowledged' } });

    expect(onAlert).toHaveBeenCalledOnce();
    expect(onAlert).toHaveBeenCalledWith(critical);
  });
});
