// Session cookie shared by server code and proxy.ts (which cannot use next/headers).
import type { Session } from '@simon/shared/api';

export const SESSION_COOKIE = 'session';

export function parseSession(value: string | undefined): Session | null {
  if (!value) return null;
  try {
    const s = JSON.parse(value) as Partial<Session>;
    return typeof s.token === 'string' && typeof s.expiresAt === 'string' && s.user ? (s as Session) : null;
  } catch {
    return null;
  }
}
