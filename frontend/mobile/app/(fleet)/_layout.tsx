// Logged-in area: one store and sync engine for every screen, in-app alert banner and push registration.

import { FleetProvider, useFleetState, type Alert, type ApiClient, type Session } from '@simon/shared';
import { Stack, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useRef, useState } from 'react';
import { View } from 'react-native';
import { AlertBanner } from '@/components/AlertBanner';
import { useFleetEngine } from '@/lib/fleet/use-fleet-engine';
import { registerForPush, watchNotificationTaps, watchTokenRefresh } from '@/lib/push/push-notifications';
import { useSession } from '@/lib/session/session-context';
import { colors, fonts } from '@/lib/theme';

const BANNER_MS = 8000;
const CONFIRM_MS = 1500;

export default function FleetLayout() {
  const { state, api } = useSession();
  if (state.status !== 'authenticated') return null;
  return <FleetArea session={state.session} api={api} />;
}

function FleetArea({ session, api }: { session: Session; api: ApiClient }) {
  const router = useRouter();
  const [banner, setBanner] = useState<Alert | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  const onAlert = useCallback((alert: Alert) => {
    setBanner(alert);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setBanner(null), BANNER_MS);
  }, []);
  const { store, sync } = useFleetEngine(session, api, onAlert);

  const openAlerts = useCallback(() => {
    setBanner(null);
    router.navigate('/alerts');
  }, [router]);

  const acknowledge = useCallback((id: string) => {
    void sync?.acknowledgeAlert(id);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setBanner(null), CONFIRM_MS);
  }, [sync]);

  useEffect(() => {
    void registerForPush(api).catch(() => {});
    const stopRefresh = watchTokenRefresh(api);
    const stopTaps = watchNotificationTaps(openAlerts);
    return () => {
      stopRefresh();
      stopTaps();
      clearTimeout(timer.current);
    };
  }, [api, session.user.id, openAlerts]);

  return (
    <FleetProvider store={store} sync={sync} isAdmin={session.user.role === 'admin'}>
      <StatusBar style="dark" />
      <View style={{ flex: 1 }}>
        <Stack screenOptions={{
          headerStyle: { backgroundColor: colors.bg },
          headerShadowVisible: false,
          headerTitleStyle: { fontFamily: fonts.semibold, fontSize: 18, color: colors.text },
          headerTintColor: colors.text,
          contentStyle: { backgroundColor: colors.bg },
        }}>
          <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
          <Stack.Screen name="vehicles/[id]" options={{ title: 'Vehículo', headerBackTitle: 'Atrás' }} />
        </Stack>
        {banner && (
          <BannerFor key={`${banner.id}:${banner.severity}`} alert={banner} onOpen={openAlerts}
            onAcknowledge={() => acknowledge(banner.id)} onDismiss={() => setBanner(null)} />
        )}
      </View>
    </FleetProvider>
  );
}

type BannerProps = { alert: Alert; onOpen: () => void; onAcknowledge: () => void; onDismiss: () => void };

function BannerFor({ alert, onOpen, onAcknowledge, onDismiss }: BannerProps) {
  const { vehicles, alerts } = useFleetState();
  const vehicle = vehicles.find((v) => v.id === alert.vehicleId);
  const current = alerts.find((a) => a.id === alert.id) ?? alert;
  return (
    <AlertBanner alert={current} vehicleName={vehicle?.name ?? 'Vehículo'} plate={vehicle?.plate} durationMs={BANNER_MS}
      onOpen={onOpen} onAcknowledge={onAcknowledge} onDismiss={onDismiss} />
  );
}
