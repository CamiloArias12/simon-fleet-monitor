// Session expiry check, with 30 s of margin.

import type { Session } from './types/api';

export function isExpired(session: Session, now: number = Date.now()): boolean {
  return Date.parse(session.expiresAt) - 30_000 <= now;
}
