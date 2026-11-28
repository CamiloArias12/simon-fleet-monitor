// Live events as SSE: the server opens the Go API WebSocket with the token from the httpOnly
// cookie and forwards each event, so the browser only talks to this origin.
// Heartbeat comments keep proxies from closing idle streams; X-Accel-Buffering stops nginx buffering.
import { API_WS_URL } from '@/lib/server/api';
import { readSession } from '@/lib/server/session';

const HEARTBEAT_MS = 25_000;

export async function GET(request: Request) {
  const session = await readSession();
  if (!session) return new Response('unauthorized', { status: 401 });

  const encoder = new TextEncoder();
  let upstream: WebSocket | null = null;
  let heartbeat: ReturnType<typeof setInterval> | undefined;

  const stream = new ReadableStream<Uint8Array>({
    start(controller) {
      let closed = false;
      const send = (chunk: string) => {
        if (!closed) controller.enqueue(encoder.encode(chunk));
      };
      const close = () => {
        if (closed) return;
        closed = true;
        clearInterval(heartbeat);
        upstream?.close();
        controller.close();
      };

      upstream = new WebSocket(`${API_WS_URL}?token=${encodeURIComponent(session.token)}`);
      upstream.onopen = () => send('event: ready\ndata: {}\n\n');
      upstream.onmessage = (msg) => send(`data: ${String(msg.data)}\n\n`);
      upstream.onclose = close;
      upstream.onerror = close;

      heartbeat = setInterval(() => send(': ping\n\n'), HEARTBEAT_MS);
      request.signal.addEventListener('abort', close);
    },
    cancel() {
      clearInterval(heartbeat);
      upstream?.close();
    },
  });

  return new Response(stream, {
    headers: {
      'Content-Type': 'text/event-stream',
      'Cache-Control': 'no-cache, no-transform',
      Connection: 'keep-alive',
      'X-Accel-Buffering': 'no',
    },
  });
}
