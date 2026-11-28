// The Go API as seen from the Next.js server; the browser never calls it. Forwards the
// browser's IP because the API rate-limits by IP.
import 'server-only';

import { createApiClient, isApiError, type ApiClient } from '@simon/shared/api';
import { headers } from 'next/headers';
import { redirect } from 'next/navigation';
import { readSession } from './session';

export const API_URL = process.env.API_URL ?? 'http://localhost:8080';

export const API_WS_URL = `${API_URL.replace(/^http/, 'ws')}/ws`;

export const SESSION_EXPIRED_PATH = '/session-expired';

export async function createServerApi(token: string | null): Promise<ApiClient> {
  const h = await headers();
  const clientIp = h.get('x-forwarded-for')?.split(',')[0]?.trim() ?? h.get('x-real-ip') ?? '';

  return createApiClient({
    baseUrl: API_URL,
    getToken: () => token,
    fetch: ((input: RequestInfo | URL, init?: RequestInit) => {
      const forwarded = new Headers(init?.headers);
      if (clientIp) forwarded.set('X-Forwarded-For', clientIp);
      return fetch(input, { ...init, headers: forwarded, cache: 'no-store' });
    }) as typeof fetch,
  });
}

export async function withUserApi<T>(call: (api: ApiClient) => Promise<T>): Promise<T> {
  const session = await readSession();
  if (!session) redirect(SESSION_EXPIRED_PATH);
  try {
    return await call(await createServerApi(session.token));
  } catch (err) {
    if (isApiError(err) && err.status === 401) redirect(SESSION_EXPIRED_PATH);
    throw err;
  }
}
