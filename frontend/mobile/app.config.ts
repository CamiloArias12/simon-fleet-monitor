// Expo native config. Per platform: Google Maps only with its key in .env, push only with its Firebase file
// (google-services.json / GoogleService-Info.plist, not committed). An iOS build with push needs a paid Apple account.

import { existsSync } from 'node:fs';
import type { ExpoConfig } from 'expo/config';

const googleMapsKey = {
  android: process.env.GOOGLE_MAPS_ANDROID_API_KEY ?? '',
  ios: process.env.GOOGLE_MAPS_IOS_API_KEY ?? '',
};

const firebaseFile = { android: './google-services.json', ios: './GoogleService-Info.plist' };
const push = { android: existsSync(firebaseFile.android), ios: existsSync(firebaseFile.ios) };

const config: ExpoConfig = {
  name: 'Simon Fleet',
  slug: 'simon-fleet',
  scheme: 'simonfleet',
  version: '0.1.0',
  orientation: 'portrait',
  icon: './assets/icon.png',
  userInterfaceStyle: 'light',
  ios: {
    bundleIdentifier: 'co.simon.fleet',
    appleTeamId: process.env.APPLE_TEAM_ID || undefined,
    supportsTablet: false,
    ...(push.ios && { googleServicesFile: firebaseFile.ios, infoPlist: { UIBackgroundModes: ['remote-notification'] } }),
  },
  android: {
    package: 'co.simon.fleet',
    adaptiveIcon: {
      foregroundImage: './assets/adaptive-foreground.png',
      backgroundImage: './assets/adaptive-background.png',
      monochromeImage: './assets/adaptive-monochrome.png',
    },
    ...(push.android && { googleServicesFile: firebaseFile.android }),
  },
  plugins: [
    'expo-router',
    ['expo-build-properties', { ios: { useFrameworks: 'dynamic' } }],
    'expo-sqlite',
    'expo-secure-store',
    'expo-status-bar',
    ['react-native-maps', {
      androidGoogleMapsApiKey: googleMapsKey.android || undefined,
      iosGoogleMapsApiKey: googleMapsKey.ios || undefined,
    }],
    ['expo-splash-screen', { image: './assets/splash-icon.png', imageWidth: 120, backgroundColor: '#1D4ED8' }],
    ['expo-notifications', { icon: './assets/notification-icon.png', color: '#2563EB' }],
    ...(push.android || push.ios ? ['@react-native-firebase/app'] : []),
    '@react-native-firebase/messaging',
  ],
  extra: {
    googleMaps: { android: googleMapsKey.android !== '', ios: googleMapsKey.ios !== '' },
    push,
  },
  experiments: { typedRoutes: true },
};

export default config;
