// Persistent outbox of offline actions, sent in order: a network error or 5xx stops and keeps the item,
// a 4xx drops it (it can never succeed). Sending twice is safe: the endpoints are idempotent.

import { isRetryable } from '../api/errors';
import type { KeyValueStorage } from '../types/platform';
import type { FlushResult, OutboxItem } from '../types/state';

const STORAGE_KEY = 'fleet:outbox';

export type Outbox = ReturnType<typeof createOutbox>;

export function createOutbox(storage: KeyValueStorage) {
  let items: OutboxItem[] = [];
  let flushing: Promise<FlushResult> | null = null;
  const listeners = new Set<() => void>();

  async function save(): Promise<void> {
    await storage.setItem(STORAGE_KEY, JSON.stringify(items));
    for (const listener of listeners) listener();
  }

  async function run(send: (item: OutboxItem) => Promise<void>): Promise<FlushResult> {
    let sent = 0;
    let dropped = 0;
    while (items.length > 0) {
      const [item] = items;
      if (!item) break;
      try {
        await send(item);
        sent++;
      } catch (err) {
        if (isRetryable(err)) {
          items = [{ ...item, attempts: item.attempts + 1 }, ...items.slice(1)];
          await save();
          break;
        }
        dropped++;
      }
      items = items.slice(1);
      await save();
    }
    return { sent, dropped, remaining: items.length };
  }

  return {
    async load(): Promise<void> {
      const raw = await storage.getItem(STORAGE_KEY);
      if (!raw) return;
      try {
        items = JSON.parse(raw) as OutboxItem[];
      } catch {
        items = [];
      }
      for (const listener of listeners) listener();
    },

    size: () => items.length,
    list: (): readonly OutboxItem[] => items,

    async add(item: Omit<OutboxItem, 'attempts'>): Promise<void> {
      if (items.some((i) => i.kind === item.kind && i.alertId === item.alertId)) return;
      items = [...items, { ...item, attempts: 0 }];
      await save();
    },

    flush(send: (item: OutboxItem) => Promise<void>): Promise<FlushResult> {
      flushing ??= run(send).finally(() => {
        flushing = null;
      });
      return flushing;
    },

    subscribe(listener: () => void): () => void {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
