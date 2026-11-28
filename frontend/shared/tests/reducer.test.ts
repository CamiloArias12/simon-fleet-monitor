// Tests for the fleet reducer.

import { describe, expect, it } from 'vitest';
import { fleetReducer, initialState, mergeVehicleState, reconnectDelay, selectActiveAlerts, selectPendingAlerts, type Alert, type FleetState, type Vehicle } from '../src';

const vehicle: Vehicle = {
  id: 'v1', devices: [{ id: 'd1', serial: 'DEV-4821-XC54', status: 'active' }], name: 'Camión 01', plate: 'KLM123', tankCapacityLiters: 60,
  state: { vehicleId: 'v1', fuel: { liters: 20, recordedAt: '2026-11-27T20:00:00Z' }, lastSeenAt: '2026-11-27T20:00:00Z' },
};

const alert = (patch: Partial<Alert> = {}): Alert => ({
  id: 'a1', vehicleId: 'v1', type: 'low_fuel', severity: 'warning', status: 'open', message: '',
  autonomyMinutes: 40, consumptionLph: 12, fuelLiters: 8, createdAt: '2026-11-27T20:00:00Z', ...patch,
});

const withData = (patch: Partial<FleetState> = {}): FleetState => ({ ...initialState, vehicles: [vehicle], ...patch });

describe('fleetReducer', () => {
  it('vehicle.updated merges the new sensor values', () => {
    const next = fleetReducer(withData(), { type: 'event/received', event: { type: 'vehicle.updated', data: {
      vehicleId: 'v1', fuel: { liters: 18, recordedAt: '2026-11-27T20:00:10Z' }, lastSeenAt: '2026-11-27T20:00:10Z',
    } } });
    expect(next.vehicles[0]?.state?.fuel?.liters).toBe(18);
  });

  it('alert lifecycle: created, then resolved', () => {
    let s = fleetReducer(withData(), { type: 'event/received', event: { type: 'alert.created', data: alert() } });
    expect(selectActiveAlerts(s.alerts)).toHaveLength(1);

    s = fleetReducer(s, { type: 'event/received', event: { type: 'alert.updated', data: alert({ status: 'resolved' }) } });
    expect(s.alerts).toHaveLength(1);
    expect(selectActiveAlerts(s.alerts)).toHaveLength(0);
  });

  it('acknowledging locally marks the alert right away (optimistic)', () => {
    const s = fleetReducer(withData({ alerts: [alert()] }), { type: 'alert/acknowledgedLocally', alertId: 'a1', at: '2026-11-27T20:05:00Z' });
    expect(s.alerts[0]?.status).toBe('acknowledged');
    expect(s.alerts[0]?.acknowledgedAt).toBe('2026-11-27T20:05:00Z');
  });

  it('an acknowledged alert stays active but is no longer pending (badge)', () => {
    const s = fleetReducer(withData({ alerts: [alert(), alert({ id: 'a2' })] }), { type: 'alert/acknowledgedLocally', alertId: 'a1', at: '2026-11-27T20:05:00Z' });
    expect(selectActiveAlerts(s.alerts)).toHaveLength(2);
    expect(selectPendingAlerts(s.alerts).map((a) => a.id)).toEqual(['a2']);
  });

  it('returns the same object when nothing changes (no re-render)', () => {
    const s = withData({ alerts: [alert({ acknowledgedAt: 'x' })] });
    expect(fleetReducer(s, { type: 'alert/acknowledgedLocally', alertId: 'a1', at: 'y' })).toBe(s);
  });

  it('a server snapshot replaces the fleet and records when it was fetched', () => {
    const s = fleetReducer(withData(), { type: 'snapshot/loaded', vehicles: [vehicle], alerts: [alert()], at: '2026-11-27T20:01:00Z' });
    expect(s.alerts).toHaveLength(1);
    expect(s.lastSyncedAt).toBe('2026-11-27T20:01:00Z');
  });

  it('an older snapshot (page cached offline) never replaces newer data', () => {
    const s = withData({ alerts: [alert({ status: 'acknowledged' })], lastSyncedAt: '2026-11-27T20:05:00Z' });
    expect(fleetReducer(s, { type: 'snapshot/loaded', vehicles: [], alerts: [alert()], at: '2026-11-27T20:01:00Z' })).toBe(s);
  });

  it('a snapshot keeps live sensor readings newer than itself', () => {
    const live = withData({ vehicles: [{ ...vehicle, state: { ...vehicle.state!, fuel: { liters: 15, recordedAt: '2026-11-27T20:00:30Z' } } }] });
    const s = fleetReducer(live, { type: 'snapshot/loaded', vehicles: [vehicle], alerts: null, at: '2026-11-27T20:00:40Z' });
    expect(s.vehicles[0]?.state?.fuel?.liters).toBe(15);
  });

  it('restoring the cache keeps newer server data but adds cached history', () => {
    const fromServer = withData({ alerts: [alert({ status: 'resolved' })], lastSyncedAt: '2026-11-27T20:10:00Z' });
    const history = { 'v1|1h': { data: { gps: [], fuel: [] }, fetchedAt: '2026-11-27T19:00:00Z' } };
    const cached: FleetState = { ...initialState, alerts: [alert()], history, lastSyncedAt: '2026-11-27T20:00:00Z' };

    const s = fleetReducer(fromServer, { type: 'state/hydrated', state: cached });
    expect(s.alerts[0]?.status).toBe('resolved');
    expect(s.history['v1|1h']).toBeDefined();
  });

  it('restoring a newer cache replaces older data (page served offline)', () => {
    const cached: FleetState = { ...initialState, alerts: [alert()], lastSyncedAt: '2026-11-27T20:10:00Z' };
    const s = fleetReducer(withData({ lastSyncedAt: '2026-11-27T20:00:00Z' }), { type: 'state/hydrated', state: cached });
    expect(s).toBe(cached);
  });

  it('reset clears everything (logout)', () => {
    expect(fleetReducer(withData(), { type: 'state/reset' })).toEqual(initialState);
  });
});

describe('mergeVehicleState', () => {
  it('an older update never overwrites newer sensor data', () => {
    const merged = mergeVehicleState(vehicle.state, {
      vehicleId: 'v1', fuel: { liters: 50, recordedAt: '2026-11-27T19:00:00Z' }, lastSeenAt: '2026-11-27T19:00:00Z',
    });
    expect(merged.fuel?.liters).toBe(20);
    expect(merged.lastSeenAt).toBe('2026-11-27T20:00:00Z');
  });
});

describe('reconnectDelay', () => {
  it('backs off exponentially up to 30 s', () => {
    expect([0, 1, 2, 3, 10].map((a) => reconnectDelay(a))).toEqual([1000, 2000, 4000, 8000, 30000]);
  });
});
