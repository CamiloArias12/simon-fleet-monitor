// FCM push: high-importance Android channel (heads-up), token registration, logout cleanup and taps; a no-op without
// the Firebase file. forgetPushToken() only invalidates on the phone (no valid JWT); FCM then reports it and the API drops it.

import {
  AuthorizationStatus,
  deleteToken,
  getInitialNotification,
  getMessaging,
  getToken,
  onNotificationOpenedApp,
  onTokenRefresh,
  requestPermission as requestMessagingPermission,
  setBackgroundMessageHandler,
} from '@react-native-firebase/messaging';
import type { ApiClient } from '@simon/shared';
import { AndroidImportance, AndroidNotificationVisibility, setNotificationChannelAsync } from 'expo-notifications';
import { PermissionsAndroid, Platform } from 'react-native';
import { config } from '../config';
import { vehicleIdOf } from './notification-data';

const ALERT_CHANNEL_ID = 'fuel-alerts';

export function initPushInBackground(): void {
  if (!config.pushEnabled) return;
  setBackgroundMessageHandler(getMessaging(), async () => {});
}

async function requestPermission(): Promise<boolean> {
  if (Platform.OS === 'ios') {
    const status = await requestMessagingPermission(getMessaging());
    return status === AuthorizationStatus.AUTHORIZED || status === AuthorizationStatus.PROVISIONAL;
  }
  if (Platform.OS !== 'android' || Platform.Version < 33) return true;
  const result = await PermissionsAndroid.request(PermissionsAndroid.PERMISSIONS.POST_NOTIFICATIONS);
  return result === PermissionsAndroid.RESULTS.GRANTED;
}

async function createAlertChannel(): Promise<void> {
  if (Platform.OS !== 'android') return;
  await setNotificationChannelAsync(ALERT_CHANNEL_ID, {
    name: 'Alertas de combustible',
    description: 'Vehículos con menos de 1 hora de combustible',
    importance: AndroidImportance.MAX,
    vibrationPattern: [0, 250, 150, 250],
    lightColor: '#DC2626',
    lockscreenVisibility: AndroidNotificationVisibility.PUBLIC,
  });
}

export async function registerForPush(api: ApiClient): Promise<string | null> {
  if (!config.pushEnabled) return null;
  await createAlertChannel();
  if (!(await requestPermission())) return null;
  const token = await getToken(getMessaging());
  await api.registerPushToken(token, Platform.OS === 'ios' ? 'ios' : 'android');
  return token;
}

export function watchTokenRefresh(api: ApiClient): () => void {
  if (!config.pushEnabled) return () => {};
  return onTokenRefresh(getMessaging(), (token) => {
    void api.registerPushToken(token, Platform.OS === 'ios' ? 'ios' : 'android').catch(() => {});
  });
}

export async function unregisterFromPush(api: ApiClient): Promise<void> {
  if (!config.pushEnabled) return;
  try {
    await api.unregisterPushToken(await getToken(getMessaging()));
  } catch {
  }
}

export async function forgetPushToken(): Promise<void> {
  if (!config.pushEnabled) return;
  await deleteToken(getMessaging()).catch(() => {});
}

let initialNotificationHandled = false;

export function watchNotificationTaps(open: (vehicleId: string) => void): () => void {
  if (!config.pushEnabled) return () => {};
  const messaging = getMessaging();
  if (!initialNotificationHandled) {
    initialNotificationHandled = true;
    void getInitialNotification(messaging).then((m) => {
      const id = vehicleIdOf(m);
      if (id) open(id);
    });
  }
  return onNotificationOpenedApp(messaging, (m) => {
    const id = vehicleIdOf(m);
    if (id) open(id);
  });
}
