// Vehicle detail with speed/fuel history. The cache key is per range so the offline copy is found.

import Ionicons from '@expo/vector-icons/Ionicons';
import { deviceSerials, formatAutonomy, formatLiters, isOnline, timeAgo, useFuelLevel, useHistory, useVehicle, type Point } from '@simon/shared';
import { Stack, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { LineChart } from '@/components/LineChart';
import { SyncBanner } from '@/components/SyncBanner';
import { AppText } from '@/components/ui/AppText';
import { Chip } from '@/components/ui/Chip';
import { FuelBar } from '@/components/ui/FuelBar';
import { StatTile } from '@/components/ui/StatTile';
import { colors, fonts, fuelTone, radius, shadow, space, toneColors } from '@/lib/theme';
import { useNow } from '@/lib/use-now';

const RANGES = { '1h': 3_600_000, '6h': 21_600_000, '24h': 86_400_000 } as const;
type Range = keyof typeof RANGES;

type Query = { range: Range; from: string };
const queryFor = (range: Range): Query => ({ range, from: new Date(Date.now() - RANGES[range]).toISOString() });

export default function VehicleScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const vehicle = useVehicle(id);
  const levelOf = useFuelLevel();
  const now = useNow();
  const [query, setQuery] = useState<Query>(() => queryFor('1h'));

  const { data, fetchedAt } = useHistory(id, { sensors: ['gps', 'fuel'], from: query.from, limit: 2000 }, `${id}|${query.range}`);

  const speed = useMemo<Point[]>(() => (data?.gps ?? []).map((p) => ({ t: Date.parse(p.recordedAt), value: p.speedKmh })), [data]);
  const fuel = useMemo<Point[]>(() => (data?.fuel ?? []).map((p) => ({ t: Date.parse(p.recordedAt), value: p.liters })), [data]);

  if (!vehicle) {
    return (
      <View style={styles.center}>
        <Stack.Screen options={{ title: 'Vehículo' }} />
        <Ionicons name="car-outline" size={32} color={colors.textSubtle} />
        <AppText color={colors.textMuted}>Vehículo no encontrado</AppText>
      </View>
    );
  }
  const s = vehicle.state;
  const estimate = s?.fuelEstimate;
  const liters = s?.fuel?.liters;
  const pct = liters === undefined ? undefined : (liters / vehicle.tankCapacityLiters) * 100;
  const tone = fuelTone(levelOf(vehicle));
  const online = isOnline(vehicle, now);

  return (
    <View style={{ flex: 1, backgroundColor: colors.bg }}>
      <Stack.Screen options={{ title: vehicle.name }} />
      <ScrollView contentContainerStyle={styles.content}>
        <SyncBanner />

        <View style={styles.hero}>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <View style={{ gap: 4 }}>
              <AppText variant="mono" color={colors.textSubtle}>{deviceSerials(vehicle)}</AppText>
              <View style={styles.plate}><AppText variant="label" style={{ fontFamily: fonts.semibold, letterSpacing: 1 }}>{vehicle.plate}</AppText></View>
            </View>
            {s ? <Chip label={online ? 'En línea' : `Visto ${timeAgo(s.lastSeenAt, now)}`} tone={online ? 'success' : 'neutral'} dot /> : <Chip label="Sin datos" />}
          </View>

          <View style={{ gap: space.sm }}>
            <AppText variant="label" color={colors.textMuted}>Combustible</AppText>
            <View style={{ flexDirection: 'row', alignItems: 'baseline', gap: space.sm }}>
              <AppText variant="display" style={{ fontSize: 34, lineHeight: 40 }} color={toneColors[tone].fg}>
                {pct === undefined ? '—' : `${Math.round(pct)}%`}
              </AppText>
              <AppText variant="label" color={colors.textMuted}>
                {liters === undefined ? '' : `${formatLiters(liters)} de ${vehicle.tankCapacityLiters} L`}
              </AppText>
            </View>
            <FuelBar percent={pct} tone={tone} height={10} />
          </View>
        </View>

        <View style={styles.grid}>
          <StatTile icon="speedometer-outline" label="Velocidad" value={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : '—'} tone="primary" style={styles.tile} />
          <StatTile icon="thermometer-outline" label="Temperatura" value={s?.temperature ? `${Math.round(s.temperature.celsius)} °C` : '—'} tone="warning" style={styles.tile} />
          {estimate ? (
            <StatTile icon="time-outline" label="Autonomía" style={styles.tile} tone={tone}
              value={estimate.confident ? formatAutonomy(estimate.autonomyMinutes) : 'Calculando…'}
              hint={estimate.confident ? `${estimate.consumptionLph.toFixed(1)} L/h` : 'Pocos datos todavía'} />
          ) : (
            <StatTile icon="pulse-outline" label="Última señal" value={s ? timeAgo(s.lastSeenAt, now) : '—'} style={styles.tile} />
          )}
          <StatTile icon="navigate-outline" label="Rumbo" value={s?.gps?.headingDeg !== undefined ? `${Math.round(s.gps.headingDeg)}°` : '—'} style={styles.tile} />
        </View>

        <View style={styles.sectionHeader}>
          <AppText variant="overline" color={colors.textSubtle}>Historial</AppText>
          <View style={styles.segmented} accessibilityRole="tablist">
            {(Object.keys(RANGES) as Range[]).map((r) => {
              const on = query.range === r;
              return (
                <Pressable key={r} onPress={() => setQuery(queryFor(r))} testID={`range-${r}`}
                  accessibilityRole="tab" accessibilityState={{ selected: on }} style={[styles.segment, on && styles.segmentOn]}>
                  <AppText variant="label" color={on ? colors.text : colors.textMuted}>{r}</AppText>
                </Pressable>
              );
            })}
          </View>
        </View>

        <LineChart title="Velocidad" unit="km/h" points={speed} color={colors.primary}
          current={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : undefined} />
        <LineChart title="Combustible" unit="L" points={fuel} color={colors.success} yMax={vehicle.tankCapacityLiters}
          current={liters === undefined ? undefined : formatLiters(liters)} />

        <AppText variant="caption" color={colors.textSubtle} style={{ textAlign: 'center' }} testID="history-updated">
          {fetchedAt ? `Historial actualizado ${timeAgo(fetchedAt, now)}` : 'Cargando historial…'}
        </AppText>
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: space.sm, backgroundColor: colors.bg },
  content: { padding: space.lg, gap: space.lg, paddingBottom: space.xxl },
  hero: { backgroundColor: colors.surface, borderRadius: radius.xl, padding: space.xl, gap: space.xl, ...shadow },
  plate: { alignSelf: 'flex-start', borderWidth: 1.5, borderColor: colors.text, borderRadius: 6, paddingHorizontal: 8, paddingVertical: 2, backgroundColor: '#FFD84D' },
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: space.md },
  tile: { flexBasis: '47%', flexGrow: 1 },
  sectionHeader: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginTop: space.xs },
  segmented: { flexDirection: 'row', backgroundColor: colors.neutralSoft, borderRadius: radius.md, padding: 3 },
  segment: { paddingHorizontal: 14, paddingVertical: 6, borderRadius: radius.sm },
  segmentOn: { backgroundColor: colors.surface, ...shadow },
});
