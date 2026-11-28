// RealtimeSource on an EventSource to /api/events: same origin, so the session cookie goes along
// and no token reaches the page. Reopens with backoff when EventSource gives up (401, 5xx).
import { reconnectDelay, type FleetEvent, type RealtimeSource } from '@simon/shared';

export function createEventSourceRealtime(url = '/api/events'): RealtimeSource {
  let source: EventSource | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let attempt = 0;
  let everReady = false;
  let stopped = false;

  function open(h: Parameters<RealtimeSource['connect']>[0]): void {
    if (stopped) return;
    h.onStatusChange('connecting');
    const es = new EventSource(url);
    source = es;

    es.addEventListener('ready', () => {
      h.onStatusChange('open');
      if (everReady) h.onReconnect();
      everReady = true;
      attempt = 0;
    });
    es.onmessage = (msg) => {
      try {
        h.onEvent(JSON.parse(String(msg.data)) as FleetEvent);
      } catch {
      }
    };
    es.onerror = () => {
      h.onStatusChange('closed');
      if (es.readyState === EventSource.CLOSED) timer = setTimeout(() => open(h), reconnectDelay(attempt++));
    };
  }

  return {
    connect(handlers) {
      stopped = false;
      open(handlers);
    },
    close() {
      stopped = true;
      clearTimeout(timer);
      source?.close();
      source = null;
    },
  };
}
