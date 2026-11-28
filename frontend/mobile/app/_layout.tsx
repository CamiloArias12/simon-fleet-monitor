// Root layout: session, fonts and route guard; keeps the native splash until the first real screen.

import { Inter_400Regular, Inter_500Medium, Inter_600SemiBold, Inter_700Bold, useFonts } from '@expo-google-fonts/inter';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { initPushInBackground } from '@/lib/push/push-notifications';
import { SessionProvider, useSession } from '@/lib/session/session-context';
import { colors } from '@/lib/theme';

void SplashScreen.preventAutoHideAsync();
initPushInBackground();

export default function RootLayout() {
  const [fontsLoaded] = useFonts({ Inter_400Regular, Inter_500Medium, Inter_600SemiBold, Inter_700Bold });
  return (
    <SessionProvider>
      <RootStack fontsLoaded={fontsLoaded} />
      <StatusBar style="dark" />
    </SessionProvider>
  );
}

function RootStack({ fontsLoaded }: { fontsLoaded: boolean }) {
  const { state } = useSession();
  const ready = fontsLoaded && state.status !== 'loading';

  useEffect(() => {
    if (ready) void SplashScreen.hideAsync();
  }, [ready]);

  if (!ready) return null;
  const authenticated = state.status === 'authenticated';
  return (
    <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.bg } }}>
      <Stack.Protected guard={authenticated}>
        <Stack.Screen name="(fleet)" />
      </Stack.Protected>
      <Stack.Protected guard={!authenticated}>
        <Stack.Screen name="login" />
      </Stack.Protected>
    </Stack>
  );
}
