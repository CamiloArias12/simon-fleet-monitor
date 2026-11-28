// Bottom tabs (map, alerts, fleet) with the user menu; the alerts tab is hidden for viewers.

import Ionicons from '@expo/vector-icons/Ionicons';
import { usePendingAlerts } from '@simon/shared';
import Tabs from 'expo-router/js-tabs';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { UserMenu } from '@/components/UserMenu';
import { useSession } from '@/lib/session/session-context';
import { colors, fonts } from '@/lib/theme';

export default function TabsLayout() {
  const insets = useSafeAreaInsets();
  const { state, logout } = useSession();
  const user = state.status === 'authenticated' ? state.session.user : null;
  const isAdmin = user?.role === 'admin';
  const pendingAlerts = usePendingAlerts().length;

  return (
    <Tabs
      screenOptions={{
        headerStyle: { backgroundColor: colors.bg },
        headerShadowVisible: false,
        headerTitleAlign: 'left',
        headerTitleStyle: { fontFamily: fonts.bold, fontSize: 24, color: colors.text },
        headerRight: () => (user ? <UserMenu user={user} onLogout={() => void logout()} /> : null),
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarLabelStyle: { fontFamily: fonts.medium, fontSize: 12 },
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border, height: 64 + insets.bottom, paddingTop: 6, paddingBottom: insets.bottom + 6 },
      }}
    >
      <Tabs.Screen name="index" options={{
        title: 'Mapa',
        tabBarIcon: ({ color, size, focused }) => <Ionicons name={focused ? 'map' : 'map-outline'} color={String(color)} size={size} />,
      }} />
      <Tabs.Screen name="alerts" options={{
        title: 'Alertas',
        href: isAdmin ? undefined : null,
        tabBarBadge: pendingAlerts > 0 ? pendingAlerts : undefined,
        tabBarBadgeStyle: { backgroundColor: colors.danger, fontFamily: fonts.semibold, fontSize: 11 },
        tabBarIcon: ({ color, size, focused }) => <Ionicons name={focused ? 'notifications' : 'notifications-outline'} color={String(color)} size={size} />,
      }} />
      <Tabs.Screen name="list" options={{
        title: 'Flota',
        tabBarIcon: ({ color, size, focused }) => <Ionicons name={focused ? 'car-sport' : 'car-sport-outline'} color={String(color)} size={size} />,
      }} />
    </Tabs>
  );
}
