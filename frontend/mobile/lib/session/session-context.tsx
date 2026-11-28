// Session on the phone: restore, login, logout and the API client. Ending a session wipes the offline cache and
// invalidates the push token, also when it expired or the API rejected it, so a logged-out phone gets no alerts.

import { claimOfflineData, clearOfflineData, createApiClient, isExpired, type ApiClient, type Session } from '@simon/shared';
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { config } from '../config';
import { createSecureSessionStorage } from '../platform/secure-session';
import { createSqliteStorage } from '../platform/sqlite-storage';
import { forgetPushToken, unregisterFromPush } from '../push/push-notifications';

export type SessionState =
  | { status: 'loading' }
  | { status: 'anonymous' }
  | { status: 'authenticated'; session: Session };

type SessionContextValue = {
  state: SessionState;
  api: ApiClient;
  login: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
};

const SessionContext = createContext<SessionContextValue | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const [sessionStorage] = useState(createSecureSessionStorage);
  const [offlineStorage] = useState(() => createSqliteStorage());
  const [state, setState] = useState<SessionState>({ status: 'loading' });

  const endSession = useCallback(async () => {
    await Promise.all([sessionStorage.clear(), clearOfflineData(offlineStorage), forgetPushToken()]);
    setState({ status: 'anonymous' });
  }, [sessionStorage, offlineStorage]);

  const api = useMemo(
    () =>
      createApiClient({
        baseUrl: config.apiUrl,
        getToken: async () => (await sessionStorage.get())?.token ?? null,
        onUnauthorized: () => void endSession(),
      }),
    [sessionStorage, endSession],
  );

  const logout = useCallback(async () => {
    await unregisterFromPush(api);
    await endSession();
  }, [api, endSession]);

  useEffect(() => {
    void sessionStorage.get().then(async (session) => {
      if (session && !isExpired(session)) {
        setState({ status: 'authenticated', session });
      } else {
        await Promise.all([sessionStorage.clear(), forgetPushToken()]);
        setState({ status: 'anonymous' });
      }
    });
  }, [sessionStorage]);

  const login = useCallback(
    async (email: string, password: string) => {
      const res = await api.login(email, password);
      const session: Session = { token: res.token, expiresAt: res.expiresAt, user: res.user };
      await claimOfflineData(offlineStorage, session.user.id);
      await sessionStorage.set(session);
      setState({ status: 'authenticated', session });
    },
    [api, sessionStorage, offlineStorage],
  );

  const value = useMemo(() => ({ state, api, login, logout }), [state, api, login, logout]);
  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionContextValue {
  const value = useContext(SessionContext);
  if (!value) throw new Error('useSession must be used inside <SessionProvider>');
  return value;
}
