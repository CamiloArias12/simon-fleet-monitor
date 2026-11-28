// NetworkMonitor on navigator.onLine, which only sees the network interface; the sync engine
// also treats failed requests as offline.
import type { NetworkMonitor } from '@simon/shared';

export function createBrowserNetworkMonitor(): NetworkMonitor {
  return {
    isOnline: () => (typeof navigator === 'undefined' ? true : navigator.onLine),
    subscribe(listener) {
      const online = () => listener(true);
      const offline = () => listener(false);
      window.addEventListener('online', online);
      window.addEventListener('offline', offline);
      return () => {
        window.removeEventListener('online', online);
        window.removeEventListener('offline', offline);
      };
    },
  };
}
