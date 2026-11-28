// App config: EXPO_PUBLIC_* inlined by Metro, plus this platform's flags set by app.config.ts.

import Constants from 'expo-constants';
import { Platform } from 'react-native';

const platform = Platform.OS === 'ios' ? 'ios' : 'android';
const extra = Constants.expoConfig?.extra;

export const config = {
  apiUrl: process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080',
  wsUrl: process.env.EXPO_PUBLIC_WS_URL ?? 'ws://localhost:8080/ws',
  googleMapsEnabled: extra?.googleMaps?.[platform] === true,
  pushEnabled: extra?.push?.[platform] === true,
};
