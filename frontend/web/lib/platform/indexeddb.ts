// KeyValueStorage on IndexedDB: asynchronous (never freezes the page) and far larger than localStorage.
import type { KeyValueStorage } from '@simon/shared';

export function createIndexedDbStorage(dbName = 'simon-fleet', storeName = 'kv'): KeyValueStorage {
  let connection: Promise<IDBDatabase> | null = null;

  function open(): Promise<IDBDatabase> {
    connection ??= new Promise((resolve, reject) => {
      const request = indexedDB.open(dbName, 1);
      request.onupgradeneeded = () => request.result.createObjectStore(storeName);
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => {
        connection = null;
        reject(request.error);
      };
    });
    return connection;
  }

  async function run<T>(mode: IDBTransactionMode, makeRequest: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
    const db = await open();
    return new Promise((resolve, reject) => {
      const tx = db.transaction(storeName, mode);
      const request = makeRequest(tx.objectStore(storeName));
      tx.oncomplete = () => resolve(request.result);
      tx.onerror = () => reject(tx.error);
      tx.onabort = () => reject(tx.error);
    });
  }

  return {
    getItem: async (key) => (await run<string | undefined>('readonly', (s) => s.get(key))) ?? null,
    setItem: async (key, value) => {
      await run('readwrite', (s) => s.put(value, key));
    },
    removeItem: async (key) => {
      await run('readwrite', (s) => s.delete(key));
    },
  };
}
