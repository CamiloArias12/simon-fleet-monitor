// Vehicle card: identity, live status, fuel gauge and key metrics.

import Ionicons from '@expo/vector-icons/Ionicons';
import { deviceSerials, formatAutonomy, formatLiters, isOnline, timeAgo, useFuelLevel, type Vehicle } from '@simon/shared';
import { useRouter } from 'expo-router';
import { Pressable, StyleSheet, View } from 'react-native';
import { AppText } from '@/components/ui/AppText';
import { Chip } from '@/components/ui/Chip';
import { FuelBar } from '@/components/ui/FuelBar';
import { colors, fuelTone, radius, shadow, space, toneColors } from '@/lib/theme';

type Props = { vehicle: Vehicle; now: number };

export function VehicleCard({ vehicle: v, now }: Props) {
  const s = v.state;
  const fuel = s?.fuel?.liters;
  const pct = fuel === undefined ? undefined : (fuel / v.tankCapacityLiters) * 100;
  const online = isOnline(v, now);
  const levelOf = useFuelLevel();
  const tone = fuelTone(levelOf(v));
  const estimate = s?.fuelEstimate;
  const router = useRouter();

  return (
      <Pressable testID={`vehicle-${v.plate}`} accessibilityRole="button" accessibilityHint="Ver historial"
        onPress={() => router.push({ pathname: '/vehicles/[id]', params: { id: v.id } })}
        style={({ pressed }) => [styles.card, pressed && { transform: [{ scale: 0.99 }], opacity: 0.95 }]}>
        <View style={styles.header}>
          <View style={[styles.avatar, { backgroundColor: toneColors[tone].bg }]}>
            <Ionicons name="car-sport" size={20} color={toneColors[tone].fg} />
          </View>
          <View style={{ flex: 1, gap: 2 }}>
            <AppText variant="headline" numberOfLines={1}>{v.name}</AppText>
            <AppText variant="mono" color={colors.textSubtle}>{v.plate} · {deviceSerials(v)}</AppText>
          </View>
          {s ? (
            <Chip label={online ? 'En línea' : timeAgo(s.lastSeenAt, now)} tone={online ? 'success' : 'neutral'} dot />
          ) : (
            <Chip label="Sin datos" />
          )}
        </View>

        <View style={styles.fuel}>
          <View style={styles.fuelRow}>
            <AppText variant="label" color={colors.textMuted}>Combustible</AppText>
            <AppText variant="value">
              {fuel === undefined ? '—' : `${formatLiters(fuel)}`}
              {pct !== undefined && <AppText variant="label" color={toneColors[tone].fg}>{`  ${Math.round(pct)}%`}</AppText>}
            </AppText>
          </View>
          <FuelBar percent={pct} tone={tone} />
        </View>

        <View style={styles.metrics}>
          <Metric icon="speedometer-outline" value={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : '—'} />
          <Metric icon="thermometer-outline" value={s?.temperature ? `${Math.round(s.temperature.celsius)} °C` : '—'} />
          {estimate && (
            <Metric icon="time-outline" value={estimate.confident ? formatAutonomy(estimate.autonomyMinutes) : 'Calculando…'} />
          )}
          <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} style={{ marginLeft: 'auto' }} />
        </View>
      </Pressable>
  );
}

function Metric({ icon, value }: { icon: keyof typeof Ionicons.glyphMap; value: string }) {
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 5 }}>
      <Ionicons name={icon} size={15} color={colors.textMuted} />
      <AppText variant="label">{value}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: space.lg, gap: space.md, ...shadow },
  header: { flexDirection: 'row', alignItems: 'center', gap: space.md },
  avatar: { width: 42, height: 42, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center' },
  fuel: { gap: 6 },
  fuelRow: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'baseline' },
  metrics: { flexDirection: 'row', alignItems: 'center', gap: space.lg, paddingTop: space.md, borderTopWidth: 1, borderTopColor: colors.divider },
});
