// Centered full-screen message, usable from server and client.
export function FullScreenMessage({ text }: { text: string }) {
  return <div className="flex h-dvh items-center justify-center text-muted">{text}</div>;
}
