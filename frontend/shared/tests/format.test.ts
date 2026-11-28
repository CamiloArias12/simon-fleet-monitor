// Tests for the display helpers.

import { describe, expect, it } from 'vitest';
import { deviceSerials, formatAutonomy, fuelLevel, isOnline, timeAgo, type Vehicle } from '../src';

const vehicle = (patch: Partial<Vehicle['state']> = {}): Vehicle => ({
  id: 'v1', devices: [{ id: 'd1', serial: 'DEV-****-XC54', status: 'active' }], name: 'Camión 01', plate: 'KLM123', tankCapacityLiters: 60,
  state: { vehicleId: 'v1', lastSeenAt: '2026-11-27T20:00:00Z', ...patch },
});

describe('formatAutonomy', () => {
  it.each([
    [undefined, 'Sin consumo'],
    [40.4, '40 min'],
    [60, '1 h'],
    [135, '2 h 15 min'],
  ])('%s → %s', (min, text) => expect(formatAutonomy(min)).toBe(text));
});

describe('timeAgo', () => {
  const now = Date.parse('2026-11-27T20:00:00Z');
  it.each([
    ['2026-11-27T19:59:55Z', 'hace 5 s'],
    ['2026-11-27T19:57:00Z', 'hace 3 min'],
    ['2026-11-27T18:00:00Z', 'hace 2 h'],
    ['2026-11-23T20:00:00Z', 'hace 4 d'],
    ['2026-11-27T20:00:10Z', 'hace 0 s'],
  ])('%s → %s', (iso, text) => expect(timeAgo(iso, now)).toBe(text));
});

describe('fuelLevel', () => {
  it('uses the predicted autonomy when available (admins)', () => {
    const est = (autonomyMinutes: number) => ({
      fuelEstimate: { confident: true, autonomyMinutes, currentLiters: 30, consumptionLph: 12, estimatedAt: '' },
      fuel: { liters: 30, recordedAt: '' },
    });
    expect(fuelLevel(vehicle(est(10)))).toBe('critical');
    expect(fuelLevel(vehicle(est(45)))).toBe('low');
    expect(fuelLevel(vehicle(est(120)))).toBe('ok');
  });

  it('falls back to the tank percentage (viewers)', () => {
    expect(fuelLevel(vehicle({ fuel: { liters: 5, recordedAt: '' } }))).toBe('critical');
    expect(fuelLevel(vehicle({ fuel: { liters: 12, recordedAt: '' } }))).toBe('low');
    expect(fuelLevel(vehicle({ fuel: { liters: 40, recordedAt: '' } }))).toBe('ok');
    expect(fuelLevel(vehicle())).toBe('unknown');
  });
});

describe('isOnline', () => {
  const now = Date.parse('2026-11-27T20:00:20Z');
  it('is online if it reported in the last 30 s', () => {
    expect(isOnline(vehicle(), now)).toBe(true);
    expect(isOnline(vehicle(), now + 60_000)).toBe(false);
  });
});

describe('deviceSerials', () => {
  it('joins the serials of every device', () => {
    const v = { ...vehicle(), devices: [{ id: 'd1', serial: 'DEV-****-XC54', status: 'active' as const }, { id: 'd2', serial: 'DEV-****-QA10', status: 'active' as const }] };
    expect(deviceSerials(v)).toBe('DEV-****-XC54, DEV-****-QA10');
  });

  it('says when a vehicle has no device', () => {
    expect(deviceSerials({ ...vehicle(), devices: [] })).toBe('Sin dispositivo');
  });
});
