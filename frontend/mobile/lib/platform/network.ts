// NetworkMonitor on NetInfo. NetInfo is async, so isOnline() returns the last known value (online until the first event).

import type { NetworkMonitor } from '@simon/shared';
import NetInfo, { type NetInfoState } from '@react-native-community/netinfo';

const isUp = (s: NetInfoState) => s.isConnected !== false && s.isInternetReachable !== false;

export function createNetInfoMonitor(): NetworkMonitor {
  let online = true;
  return {
    isOnline: () => online,
    subscribe(listener) {
      let last = online;
      return NetInfo.addEventListener((state) => {
        online = isUp(state);
        if (online === last) return;
        last = online;
        listener(online);
      });
    },
  };
}
