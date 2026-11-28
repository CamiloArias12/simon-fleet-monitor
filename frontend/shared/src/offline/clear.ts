// Wipes or claims the offline data so a user never sees a previous user's cache on the same device.

import type { KeyValueStorage } from '../types/platform';

const OFFLINE_KEYS = ['fleet:state', 'fleet:outbox', 'fleet:owner'];

export async function clearOfflineData(storage: KeyValueStorage): Promise<void> {
  await Promise.all(OFFLINE_KEYS.map((key) => storage.removeItem(key)));
}

const OWNER_KEY = 'fleet:owner';

export async function claimOfflineData(storage: KeyValueStorage, userId: string): Promise<void> {
  const owner = await storage.getItem(OWNER_KEY);
  if (owner === userId) return;
  if (owner !== null) await clearOfflineData(storage);
  await storage.setItem(OWNER_KEY, userId);
}
