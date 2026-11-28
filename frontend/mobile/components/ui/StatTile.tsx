// A metric tile with its icon.

import Ionicons from '@expo/vector-icons/Ionicons';
import { View, type ViewStyle } from 'react-native';
import { colors, radius, space, toneColors, type Tone } from '@/lib/theme';
import { AppText } from './AppText';

type Props = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  value: string;
  hint?: string;
  tone?: Tone;
  style?: ViewStyle;
};

export function StatTile({ icon, label, value, hint, tone = 'neutral', style }: Props) {
  const c = toneColors[tone];
  return (
    <View style={[{ backgroundColor: colors.surface, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border, padding: space.md, gap: space.sm }, style]}>
      <View style={{ width: 30, height: 30, borderRadius: radius.sm, backgroundColor: c.bg, alignItems: 'center', justifyContent: 'center' }}>
        <Ionicons name={icon} size={16} color={tone === 'neutral' ? colors.textMuted : c.fg} />
      </View>
      <View>
        <AppText variant="caption" color={colors.textMuted}>{label}</AppText>
        <AppText variant="title" style={{ fontSize: 18 }}>{value}</AppText>
        {hint && <AppText variant="caption" color={colors.textSubtle}>{hint}</AppText>}
      </View>
    </View>
  );
}
