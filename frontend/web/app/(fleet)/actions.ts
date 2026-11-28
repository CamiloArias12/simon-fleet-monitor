// Fleet Server Actions. They return { ok, status } instead of throwing: Next.js hides
// Server Action errors in production and the outbox needs the status to retry or drop.
'use server';

import { isApiError, type Alert } from '@simon/shared/api';
import { redirect } from 'next/navigation';
import { createServerApi } from '@/lib/server/api';
import { clearSession, readSession } from '@/lib/server/session';

export type AcknowledgeResult = { ok: true; alert: Alert } | { ok: false; status: number };

export async function acknowledgeAlertAction(alertId: string): Promise<AcknowledgeResult> {
  const session = await readSession();
  if (!session) return { ok: false, status: 401 };
  try {
    const api = await createServerApi(session.token);
    return { ok: true, alert: await api.acknowledgeAlert(alertId) };
  } catch (err) {
    return { ok: false, status: isApiError(err) ? err.status : 503 };
  }
}

export async function logoutAction(): Promise<void> {
  await clearSession();
  redirect('/login');
}
