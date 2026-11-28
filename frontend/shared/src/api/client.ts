// Typed client for the fleet API; a failed fetch becomes a NetworkError (offline).

import type { Alert, AlertFilter, ErrorResponse, History, HistoryQuery, LoginResponse, Platform, User, Vehicle } from '../types/api';
import type { ApiClientOptions } from '../types/options';
import { apiError, networkError } from './errors';

export type ApiClient = ReturnType<typeof createApiClient>;

export function createApiClient(opts: ApiClientOptions) {
  const fetchFn = opts.fetch ?? globalThis.fetch.bind(globalThis);

  async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const token = await opts.getToken();
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (body !== undefined) headers['Content-Type'] = 'application/json';
    if (token) headers.Authorization = `Bearer ${token}`;

    let res: Response;
    try {
      res = await fetchFn(opts.baseUrl + path, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch (err) {
      throw networkError(err);
    }

    if (res.status === 204) return undefined as T;
    const data: unknown = await res.json().catch(() => undefined);
    if (!res.ok) {
      if (res.status === 401 && token) opts.onUnauthorized?.();
      const e = data as Partial<ErrorResponse> | undefined;
      throw apiError(res.status, e?.error ?? `HTTP ${res.status}`, e?.details);
    }
    return data as T;
  }

  return {
    login: (email: string, password: string) => request<LoginResponse>('POST', '/auth/login', { email, password }),
    me: () => request<User>('GET', '/auth/me'),

    vehicles: () => request<Vehicle[]>('GET', '/vehicles'),
    vehicle: (id: string) => request<Vehicle>('GET', `/vehicles/${encodeURIComponent(id)}`),
    history: (id: string, q: HistoryQuery = {}) =>
      request<History>('GET', `/vehicles/${encodeURIComponent(id)}/history${toQuery({
        sensors: q.sensors?.join(','), from: q.from, to: q.to, limit: q.limit,
      })}`),

    alerts: (status: AlertFilter = 'active', limit?: number) => request<Alert[]>('GET', `/alerts${toQuery({ status, limit })}`),
    acknowledgeAlert: (id: string) => request<Alert>('POST', `/alerts/${encodeURIComponent(id)}/ack`),

    registerPushToken: (token: string, platform: Platform) => request<void>('POST', '/push-tokens', { token, platform }),
    unregisterPushToken: (token: string) => request<void>('DELETE', `/push-tokens/${encodeURIComponent(token)}`),
  };
}

function toQuery(params: Record<string, string | number | undefined>): string {
  const entries = Object.entries(params).filter(([, v]) => v !== undefined && v !== '');
  if (entries.length === 0) return '';
  return '?' + new URLSearchParams(entries.map(([k, v]) => [k, String(v)])).toString();
}
