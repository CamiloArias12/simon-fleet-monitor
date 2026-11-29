// Fleet totals: vehicles, online and low on fuel.

import Ionicons from '@expo/vector-icons/Ionicons';
import { isOnline, useFuelLevel, useIsAdmin, type Vehicle } from '@simon/shared';
import { View } from 'react-native';
import { AppText } from '@/components/ui/AppText';
import { colors, radius, shadow, space, toneColors, type Tone } from '@/lib/theme';

type Props = { vehicles: Vehicle[]; now: number };

export function FleetSummary({ vehicles, now }: Props) {
  const online = vehicles.filter((v) => isOnline(v, now)).length;
  const isAdmin = useIsAdmin();
  const levelOf = useFuelLevel();
  const lowFuel = vehicles.filter((v) => levelOf(v) === 'low' || levelOf(v) === 'critical').length;

  return (
    <View style={{ flexDirection: 'row', gap: space.sm }}>
      <Metric icon="car-sport" label="Vehículos" value={vehicles.length} tone="primary" />
      <Metric icon="radio" label="En línea" value={online} tone="success" />
      {isAdmin && <Metric icon="water" label="Comb. bajo" value={lowFuel} tone={lowFuel > 0 ? 'danger' : 'neutral'} />}
    </View>
  );
}

function Metric({ icon, label, value, tone }: { icon: keyof typeof Ionicons.glyphMap; label: string; value: number; tone: Tone }) {
  const c = toneColors[tone];
  return (
    <View style={{ flex: 1, backgroundColor: colors.surface, borderRadius: radius.lg, padding: space.md, gap: 6, ...shadow }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
        <View style={{ width: 22, height: 22, borderRadius: 6, backgroundColor: c.bg, alignItems: 'center', justifyContent: 'center' }}>
          <Ionicons name={icon} size={12} color={tone === 'neutral' ? colors.textMuted : c.fg} />
        </View>
        <AppText variant="caption" color={colors.textMuted} numberOfLines={1}>{label}</AppText>
      </View>
      <AppText variant="display" style={{ fontSize: 24, lineHeight: 28 }}>{value}</AppText>
    </View>
  );
}
