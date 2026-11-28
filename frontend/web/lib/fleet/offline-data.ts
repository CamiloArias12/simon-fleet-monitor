// Wipes the browser data on logout, SW-cached pages included (they hold fleet data).
import { clearOfflineData, type KeyValueStorage } from '@simon/shared';

export async function wipeOfflineData(storage: KeyValueStorage): Promise<void> {
  await Promise.all([
    clearOfflineData(storage),
    'caches' in globalThis ? caches.keys().then((names) => Promise.all(names.map((n) => caches.delete(n)))) : null,
  ]);
}
