// Tests for the API client.

import { describe, expect, it, vi } from 'vitest';
import { apiError, createApiClient, isApiError, isNetworkError, isRetryable, networkError } from '../src';

function fakeFetch(status: number, body?: unknown) {
  return vi.fn(async () => new Response(body === undefined ? null : JSON.stringify(body), { status }));
}

describe('createApiClient', () => {
  it('sends the bearer token and parses JSON', async () => {
    const fetch = fakeFetch(200, [{ id: 'v1' }]);
    const api = createApiClient({ baseUrl: 'http://api', getToken: () => 'tok', fetch });

    await expect(api.vehicles()).resolves.toEqual([{ id: 'v1' }]);
    const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('http://api/vehicles');
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer tok');
  });

  it('builds the history query string', async () => {
    const fetch = fakeFetch(200, {});
    const api = createApiClient({ baseUrl: 'http://api', getToken: () => 'tok', fetch });

    await api.history('v1', { sensors: ['gps', 'fuel'], limit: 50 });

    expect((fetch.mock.calls[0] as unknown as [string])[0]).toBe('http://api/vehicles/v1/history?sensors=gps%2Cfuel&limit=50');
  });

  it('turns error responses into ApiError and reports 401', async () => {
    const onUnauthorized = vi.fn();
    const api = createApiClient({
      baseUrl: 'http://api', getToken: () => 'expired', onUnauthorized,
      fetch: fakeFetch(401, { error: 'invalid or expired token' }),
    });

    const err = await api.me().catch((e: unknown) => e);
    expect(isApiError(err)).toBe(true);
    expect(isApiError(err) && err.status).toBe(401);
    expect(isApiError(err) && err.message).toBe('invalid or expired token');
    expect(onUnauthorized).toHaveBeenCalledOnce();
  });

  it('turns a failed fetch into NetworkError (offline)', async () => {
    const api = createApiClient({
      baseUrl: 'http://api', getToken: () => 'tok',
      fetch: vi.fn(async () => { throw new TypeError('Failed to fetch'); }),
    });

    const err = await api.vehicles().catch((e: unknown) => e);
    expect(isNetworkError(err)).toBe(true);
  });

  it('handles 204 No Content', async () => {
    const api = createApiClient({ baseUrl: 'http://api', getToken: () => 'tok', fetch: fakeFetch(204) });
    await expect(api.registerPushToken('t', 'ios')).resolves.toBeUndefined();
  });
});

describe('isRetryable', () => {
  it('retries offline, 429 and 5xx, not client errors', () => {
    expect(isRetryable(networkError(null))).toBe(true);
    expect(isRetryable(apiError(503, ''))).toBe(true);
    expect(isRetryable(apiError(429, ''))).toBe(true);
    expect(isRetryable(apiError(404, ''))).toBe(false);
  });
});
