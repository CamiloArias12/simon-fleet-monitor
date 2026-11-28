// Pure reducer of the fleet state. An older snapshot never replaces newer data, and per sensor the newer reading wins.

import type { Alert, Vehicle, VehicleState } from '../types/api';
import type { FleetAction, FleetState } from '../types/state';

export const initialState: FleetState = { vehicles: [], alerts: [], history: {} };

export function fleetReducer(state: FleetState, action: FleetAction): FleetState {
  switch (action.type) {
    case 'snapshot/loaded': {
      if (state.lastSyncedAt && Date.parse(action.at) <= Date.parse(state.lastSyncedAt)) return state;
      return {
        ...state,
        vehicles: mergeVehicles(state.vehicles, action.vehicles),
        alerts: action.alerts ? [...action.alerts].sort(newestFirst) : state.alerts,
        lastSyncedAt: action.at,
      };
    }

    case 'history/loaded': {
      const current = state.history[action.key];
      if (current && Date.parse(action.at) <= Date.parse(current.fetchedAt)) return state;
      return { ...state, history: { ...state.history, [action.key]: { data: action.data, fetchedAt: action.at } } };
    }

    case 'event/received': {
      const { event } = action;
      if (event.type === 'vehicle.updated') {
        return {
          ...state,
          vehicles: state.vehicles.map((v) =>
            v.id === event.data.vehicleId ? { ...v, state: mergeVehicleState(v.state, event.data) } : v,
          ),
        };
      }
      return { ...state, alerts: upsertAlert(state.alerts, event.data) };
    }

    case 'alert/acknowledgedLocally': {
      const alert = state.alerts.find((a) => a.id === action.alertId);
      if (!alert || alert.acknowledgedAt) return state;
      const status = alert.status === 'open' ? 'acknowledged' : alert.status;
      return { ...state, alerts: upsertAlert(state.alerts, { ...alert, status, acknowledgedAt: action.at }) };
    }

    case 'state/hydrated': {
      const cached = action.state;
      const currentIsNewer = state.lastSyncedAt !== undefined
        && (cached.lastSyncedAt === undefined || Date.parse(cached.lastSyncedAt) < Date.parse(state.lastSyncedAt));
      if (!currentIsNewer) return cached;
      return { ...state, history: { ...cached.history, ...state.history } };
    }

    case 'state/reset':
      return initialState;
  }
}

export function mergeVehicleState(current: VehicleState | undefined, update: VehicleState): VehicleState {
  if (!current) return update;
  return {
    vehicleId: current.vehicleId,
    gps: newer(current.gps, update.gps),
    fuel: newer(current.fuel, update.fuel),
    temperature: newer(current.temperature, update.temperature),
    fuelEstimate: update.fuelEstimate ?? current.fuelEstimate,
    lastSeenAt: later(current.lastSeenAt, update.lastSeenAt),
  };
}

function mergeVehicles(current: Vehicle[], incoming: Vehicle[]): Vehicle[] {
  const byId = new Map(current.map((v) => [v.id, v]));
  return incoming.map((v) => {
    const old = byId.get(v.id)?.state;
    if (!old) return v;
    return { ...v, state: v.state ? mergeVehicleState(old, v.state) : old };
  });
}

function newer<T extends { recordedAt: string }>(a: T | undefined, b: T | undefined): T | undefined {
  if (!a) return b;
  if (!b) return a;
  return Date.parse(b.recordedAt) >= Date.parse(a.recordedAt) ? b : a;
}

function later(a: string, b: string): string {
  return Date.parse(b) > Date.parse(a) ? b : a;
}

function upsertAlert(alerts: Alert[], alert: Alert): Alert[] {
  return [alert, ...alerts.filter((a) => a.id !== alert.id)].sort(newestFirst);
}

const newestFirst = (a: Alert, b: Alert) => Date.parse(b.createdAt) - Date.parse(a.createdAt);
