// Display helpers shared by both apps (Spanish copy).

import type { Vehicle } from './types/api';

export function formatLiters(liters: number): string {
  return `${liters.toFixed(1)} L`;
}

export function formatAutonomy(minutes: number | undefined): string {
  if (minutes === undefined) return 'Sin consumo';
  if (minutes < 60) return `${Math.round(minutes)} min`;
  const h = Math.floor(minutes / 60);
  const m = Math.round(minutes % 60);
  return m === 0 ? `${h} h` : `${h} h ${m} min`;
}

export function timeAgo(iso: string, now: number = Date.now()): string {
  const s = Math.max(0, Math.round((now - Date.parse(iso)) / 1000));
  if (s < 60) return `hace ${s} s`;
  if (s < 3600) return `hace ${Math.floor(s / 60)} min`;
  if (s < 86400) return `hace ${Math.floor(s / 3600)} h`;
  return `hace ${Math.floor(s / 86400)} d`;
}

export type FuelLevel = 'ok' | 'low' | 'critical' | 'unknown';

export function fuelLevel(v: Vehicle, showLevel = true): FuelLevel {
  if (!showLevel) return 'unknown';
  const autonomy = v.state?.fuelEstimate?.autonomyMinutes;
  if (v.state?.fuelEstimate?.confident && autonomy !== undefined) {
    if (autonomy < 15) return 'critical';
    if (autonomy < 60) return 'low';
    return 'ok';
  }
  const liters = v.state?.fuel?.liters;
  if (liters === undefined) return 'unknown';
  const pct = (liters / v.tankCapacityLiters) * 100;
  if (pct < 10) return 'critical';
  if (pct < 25) return 'low';
  return 'ok';
}

export const fuelLevelColor: Record<FuelLevel, string> = {
  ok: '#16a34a',
  low: '#f59e0b',
  critical: '#dc2626',
  unknown: '#9ca3af',
};

export function deviceSerials(v: Vehicle): string {
  return v.devices.length === 0 ? 'Sin dispositivo' : v.devices.map((d) => d.serial).join(', ');
}

export function isOnline(v: Vehicle, now: number = Date.now()): boolean {
  const last = v.state?.lastSeenAt;
  return last !== undefined && now - Date.parse(last) < 30_000;
}
