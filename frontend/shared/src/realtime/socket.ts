// RealtimeSource on the API WebSocket (mobile). Reports reconnections so the app resyncs: events sent while down are lost.

import type { FleetEvent } from '../types/api';
import type { FleetSocketOptions } from '../types/options';
import type { RealtimeHandlers, RealtimeSource } from '../types/platform';
import { reconnectDelay } from './backoff';

export function createFleetSocket(opts: FleetSocketOptions): RealtimeSource {
  const WS = opts.WebSocketImpl ?? globalThis.WebSocket;
  let ws: WebSocket | null = null;
  let attempt = 0;
  let everConnected = false;
  let stopped = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function open(h: RealtimeHandlers): Promise<void> {
    const token = await opts.getToken();
    if (!token || stopped) return;

    h.onStatusChange('connecting');
    ws = new WS(`${opts.url}?token=${encodeURIComponent(token)}`);

    ws.onopen = () => {
      h.onStatusChange('open');
      if (everConnected) h.onReconnect();
      everConnected = true;
      attempt = 0;
    };
    ws.onmessage = (msg) => {
      try {
        h.onEvent(JSON.parse(String(msg.data)) as FleetEvent);
      } catch {
      }
    };
    ws.onclose = () => {
      h.onStatusChange('closed');
      if (stopped) return;
      timer = setTimeout(() => void open(h), reconnectDelay(attempt++));
    };
  }

  return {
    connect(handlers) {
      stopped = false;
      void open(handlers);
    },
    close() {
      stopped = true;
      clearTimeout(timer);
      ws?.close();
    },
  };
}
