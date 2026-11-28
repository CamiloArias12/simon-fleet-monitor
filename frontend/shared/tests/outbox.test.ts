// Tests for the outbox.

import { describe, expect, it, vi } from 'vitest';
import { apiError, createOutbox, networkError } from '../src';
import { createMemoryStorage } from './helpers';

const item = (alertId: string) => ({ id: `ack:${alertId}`, kind: 'acknowledgeAlert' as const, alertId, createdAt: '' });

describe('Outbox', () => {
  it('survives a restart: items are persisted', async () => {
    const { storage } = createMemoryStorage();
    await createOutbox(storage).add(item('a1'));

    const reopened = createOutbox(storage);
    await reopened.load();

    expect(reopened.size()).toBe(1);
  });

  it('ignores duplicates of the same action', async () => {
    const outbox = createOutbox(createMemoryStorage().storage);
    await outbox.add(item('a1'));
    await outbox.add(item('a1'));
    expect(outbox.size()).toBe(1);
  });

  it('sends in order and empties the queue', async () => {
    const outbox = createOutbox(createMemoryStorage().storage);
    await outbox.add(item('a1'));
    await outbox.add(item('a2'));
    const sent: string[] = [];

    const res = await outbox.flush(async (i) => { sent.push(i.alertId); });

    expect(sent).toEqual(['a1', 'a2']);
    expect(res).toEqual({ sent: 2, dropped: 0, remaining: 0 });
  });

  it('stops and keeps the item when offline', async () => {
    const outbox = createOutbox(createMemoryStorage().storage);
    await outbox.add(item('a1'));
    await outbox.add(item('a2'));

    const res = await outbox.flush(async () => { throw networkError(null); });

    expect(res).toEqual({ sent: 0, dropped: 0, remaining: 2 });
    expect(outbox.list()[0]?.attempts).toBe(1);
  });

  it('drops an item the API rejects (4xx can never succeed)', async () => {
    const outbox = createOutbox(createMemoryStorage().storage);
    await outbox.add(item('gone'));
    await outbox.add(item('a2'));

    const res = await outbox.flush(async (i) => {
      if (i.alertId === 'gone') throw apiError(404, 'alert not found');
    });

    expect(res).toEqual({ sent: 1, dropped: 1, remaining: 0 });
  });

  it('concurrent flushes share one run: nothing is sent twice', async () => {
    const outbox = createOutbox(createMemoryStorage().storage);
    await outbox.add(item('a1'));
    const send = vi.fn(async () => {});

    await Promise.all([outbox.flush(send), outbox.flush(send)]);

    expect(send).toHaveBeenCalledOnce();
  });
});
