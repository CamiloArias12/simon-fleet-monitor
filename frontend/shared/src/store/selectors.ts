// Derived data from the fleet state.

import type { Alert, HistoryQuery, Vehicle } from '../types/api';
import type { FleetState } from '../types/state';

export function selectActiveAlerts(alerts: Alert[]): Alert[] {
  return alerts.filter((a) => a.status !== 'resolved');
}

export function selectPendingAlerts(alerts: Alert[]): Alert[] {
  return alerts.filter((a) => a.status === 'open');
}

export function becameCritical(previous: Alert | undefined, next: Alert): boolean {
  return next.severity === 'critical' && next.status !== 'resolved' && previous?.severity !== 'critical';
}

export function selectVehicle(state: FleetState, id: string): Vehicle | undefined {
  return state.vehicles.find((v) => v.id === id);
}

export function historyKey(vehicleId: string, q: HistoryQuery): string {
  return [vehicleId, q.sensors?.join(',') ?? '', q.from ?? '', q.to ?? '', q.limit ?? ''].join('|');
}
