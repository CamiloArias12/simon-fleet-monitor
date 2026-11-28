// System notifications: permission state (for useSyncExternalStore) and showing one;
// `tag` makes several open tabs show it only once.
export type NotificationPermissionState = NotificationPermission | 'unsupported';

const supported = () => typeof window !== 'undefined' && 'Notification' in window;

export function notificationPermission(): NotificationPermissionState {
  return supported() ? Notification.permission : 'unsupported';
}

export function subscribeToNotificationPermission(onChange: () => void): () => void {
  if (!supported() || !navigator.permissions) return () => {};
  let status: PermissionStatus | null = null;
  let stopped = false;
  void navigator.permissions.query({ name: 'notifications' }).then((s) => {
    if (stopped) return;
    status = s;
    s.addEventListener('change', onChange);
  }, () => {});
  return () => {
    stopped = true;
    status?.removeEventListener('change', onChange);
  };
}

export async function requestNotificationPermission(): Promise<NotificationPermissionState> {
  if (!supported()) return 'unsupported';
  return Notification.requestPermission();
}

export function showSystemNotification(opts: { title: string; body: string; tag: string; urgent: boolean; onClick: () => void }) {
  if (notificationPermission() !== 'granted') return;
  const n = new Notification(opts.title, { body: opts.body, tag: opts.tag, icon: '/icons/icon-192.png', requireInteraction: opts.urgent });
  n.onclick = () => {
    window.focus();
    opts.onClick();
    n.close();
  };
}
