// Fuel gauge colored by level.

import { View } from 'react-native';
import { colors, radius, toneColors, type Tone } from '@/lib/theme';

type Props = { percent: number | undefined; tone: Tone; height?: number };

export function FuelBar({ percent, tone, height = 6 }: Props) {
  const pct = Math.max(0, Math.min(100, percent ?? 0));
  return (
    <View style={{ height, borderRadius: radius.pill, backgroundColor: colors.neutralSoft, overflow: 'hidden' }}
      accessibilityRole="progressbar" accessibilityValue={{ min: 0, max: 100, now: Math.round(pct) }}>
      <View style={{ width: `${Math.max(pct, percent === undefined ? 0 : 2)}%`, height: '100%', borderRadius: radius.pill, backgroundColor: toneColors[tone].fg }} />
    </View>
  );
}
