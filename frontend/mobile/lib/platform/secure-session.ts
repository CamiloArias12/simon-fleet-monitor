// SessionStorage on SecureStore (keychain/keystore): the JWT is stored encrypted.

import type { Session, SessionStorage } from '@simon/shared';
import * as SecureStore from 'expo-secure-store';

const KEY = 'fleet.session';

export function createSecureSessionStorage(): SessionStorage {
  return {
    async get() {
      const raw = await SecureStore.getItemAsync(KEY);
      if (!raw) return null;
      try {
        return JSON.parse(raw) as Session;
      } catch {
        await SecureStore.deleteItemAsync(KEY);
        return null;
      }
    },
    set: (session) => SecureStore.setItemAsync(KEY, JSON.stringify(session)),
    clear: () => SecureStore.deleteItemAsync(KEY),
  };
}
