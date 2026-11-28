// Session in an httpOnly cookie: only the Next.js server reads the JWT. connection() before
// the expiry check, which reads the clock (never prerendered).
import 'server-only';

import { isExpired, type Session } from '@simon/shared/api';
import { cookies } from 'next/headers';
import { connection } from 'next/server';
import { parseSession, SESSION_COOKIE } from './session-cookie';

export async function readSession(): Promise<Session | null> {
  const session = parseSession((await cookies()).get(SESSION_COOKIE)?.value);
  await connection();
  return session && !isExpired(session) ? session : null;
}

export async function saveSession(session: Session): Promise<void> {
  (await cookies()).set(SESSION_COOKIE, JSON.stringify(session), {
    httpOnly: true,
    sameSite: 'lax',
    secure: process.env.NODE_ENV === 'production',
    path: '/',
    expires: new Date(session.expiresAt),
  });
}

export async function clearSession(): Promise<void> {
  (await cookies()).delete(SESSION_COOKIE);
}
