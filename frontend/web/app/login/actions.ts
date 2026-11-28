// Login Server Action: authenticates against the Go API from the server and keeps the JWT
// in an httpOnly cookie; the browser only gets the redirect.
'use server';

import { isApiError, isNetworkError } from '@simon/shared/api';
import { redirect } from 'next/navigation';
import { createServerApi } from '@/lib/server/api';
import { saveSession } from '@/lib/server/session';

export type LoginFormState = { email: string; error: string | null };

export async function loginAction(_prev: LoginFormState, formData: FormData): Promise<LoginFormState> {
  const email = String(formData.get('email') ?? '').trim();
  const password = String(formData.get('password') ?? '');
  if (!email || !password) return { email, error: 'Ingresa email y contraseña.' };

  try {
    const api = await createServerApi(null);
    const res = await api.login(email, password);
    await saveSession({ token: res.token, expiresAt: res.expiresAt, user: res.user });
  } catch (err) {
    return { email, error: loginErrorMessage(err) };
  }
  redirect('/');
}

function loginErrorMessage(err: unknown): string {
  if (isNetworkError(err)) return 'No se pudo contactar el servidor. Intenta de nuevo.';
  if (isApiError(err) && err.status === 401) return 'Email o contraseña incorrectos.';
  if (isApiError(err) && err.status === 429) return 'Demasiados intentos. Espera unos minutos.';
  return 'No se pudo iniciar sesión. Intenta de nuevo.';
}
