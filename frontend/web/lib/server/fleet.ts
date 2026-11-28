// Server data loaders. Null when the Go API is unreachable so the page renders with offline data;
// connection() first because ranges are relative to now.
import 'server-only';

import { isApiError, isNetworkError, type Alert, type History, type Session, type Vehicle } from '@simon/shared/api';
import { notFound } from 'next/navigation';
import { connection } from 'next/server';
import { RANGES, type Range } from '../fleet/ranges';
import { withUserApi } from './api';

export type FleetSnapshot = { vehicles: Vehicle[]; alerts: Alert[] | null; at: string };
export type HistorySnapshot = { data: History; at: string };

export async function loadFleetSnapshot(session: Session): Promise<FleetSnapshot | null> {
  const at = new Date().toISOString();
  try {
    const [vehicles, alerts] = await withUserApi((api) =>
      Promise.all([api.vehicles(), session.user.role === 'admin' ? api.alerts('all', 200) : null]),
    );
    return { vehicles, alerts, at };
  } catch (err) {
    if (isNetworkError(err)) return null;
    throw err;
  }
}

export async function loadHistory(vehicleId: string, range: Range): Promise<HistorySnapshot | null> {
  await connection();
  const now = Date.now();
  try {
    const data = await withUserApi((api) =>
      api.history(vehicleId, { sensors: ['gps', 'fuel'], from: new Date(now - RANGES[range]).toISOString(), limit: 2000 }),
    );
    return { data, at: new Date(now).toISOString() };
  } catch (err) {
    if (isApiError(err) && (err.status === 404 || err.status === 400)) notFound();
    if (isNetworkError(err)) return null;
    throw err;
  }
}
