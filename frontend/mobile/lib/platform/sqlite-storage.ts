// KeyValueStorage on expo-sqlite's key-value store.

import type { KeyValueStorage } from '@simon/shared';
import { SQLiteStorage } from 'expo-sqlite/kv-store';

export function createSqliteStorage(databaseName = 'simon-fleet'): KeyValueStorage {
  const db = new SQLiteStorage(databaseName);
  return {
    getItem: (key) => db.getItemAsync(key),
    setItem: (key, value) => db.setItemAsync(key, value),
    removeItem: async (key) => {
      await db.removeItemAsync(key);
    },
  };
}
