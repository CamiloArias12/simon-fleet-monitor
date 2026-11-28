// Fuel alerts screen (admins only). Acknowledging goes through the outbox, so it works offline.

import Ionicons from '@expo/vector-icons/Ionicons';
import { selectActiveAlerts, useFleetState, useFleetSync } from '@simon/shared';
import { useMemo, useState } from 'react';
import { FlatList, Pressable, View } from 'react-native';
import { AlertCard } from '@/components/AlertCard';
import { SyncBanner } from '@/components/SyncBanner';
import { AppText } from '@/components/ui/AppText';
import { colors, radius, shadow, space } from '@/lib/theme';
import { useNow } from '@/lib/use-now';

type Filter = 'active' | 'all';

export default function AlertsScreen() {
  const sync = useFleetSync();
  const { alerts, vehicles } = useFleetState();
  const now = useNow();
  const [filter, setFilter] = useState<Filter>('active');

  const active = useMemo(() => selectActiveAlerts(alerts), [alerts]);
  const shown = filter === 'active' ? active : alerts;
  const critical = active.filter((a) => a.severity === 'critical').length;
  const nameOf = (id: string) => vehicles.find((v) => v.id === id)?.name ?? 'Vehículo';

  return (
    <View style={{ flex: 1, backgroundColor: colors.bg }}>
      <SyncBanner />
      <FlatList
        data={shown}
        keyExtractor={(a) => a.id}
        renderItem={({ item }) => (
          <AlertCard alert={item} vehicleName={nameOf(item.vehicleId)} now={now}
            onAcknowledge={(id) => void sync?.acknowledgeAlert(id)} />
        )}
        contentContainerStyle={{ padding: space.lg, paddingTop: space.xs, gap: space.md }}
        ListHeaderComponent={
          <View style={{ gap: space.md, marginBottom: space.xs }}>
            <AppText variant="label" color={colors.textMuted}>
              {active.length === 0 ? 'Ninguna alerta activa.' : `${active.length} activa(s)${critical ? ` · ${critical} crítica(s)` : ''}`}
            </AppText>
            <View style={{ flexDirection: 'row', backgroundColor: colors.neutralSoft, borderRadius: radius.md, padding: 3, alignSelf: 'flex-start' }}>
              {(['active', 'all'] as const).map((f) => {
                const on = filter === f;
                return (
                  <Pressable key={f} onPress={() => setFilter(f)} accessibilityRole="tab" accessibilityState={{ selected: on }}
                    style={[{ paddingHorizontal: 14, paddingVertical: 6, borderRadius: radius.sm }, on && { backgroundColor: colors.surface, ...shadow }]}>
                    <AppText variant="label" color={on ? colors.text : colors.textMuted}>
                      {f === 'active' ? `Activas (${active.length})` : `Todas (${alerts.length})`}
                    </AppText>
                  </Pressable>
                );
              })}
            </View>
          </View>
        }
        ListEmptyComponent={
          <View style={{ alignItems: 'center', gap: space.sm, padding: space.xxl, borderRadius: radius.lg, backgroundColor: colors.surface }}>
            <View style={{ width: 44, height: 44, borderRadius: radius.md, backgroundColor: colors.successSoft, alignItems: 'center', justifyContent: 'center' }}>
              <Ionicons name="notifications-off-outline" size={22} color={colors.success} />
            </View>
            <AppText variant="headline">{filter === 'active' ? 'No hay alertas activas' : 'No hay alertas registradas'}</AppText>
            <AppText variant="label" color={colors.textMuted} style={{ textAlign: 'center' }}>
              Aparecen cuando a un vehículo le queda menos de 1 hora de combustible.
            </AppText>
          </View>
        }
        testID="alert-list"
      />
    </View>
  );
}
