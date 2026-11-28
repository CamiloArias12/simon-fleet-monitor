// Small status pill.

import Ionicons from '@expo/vector-icons/Ionicons';
import { View, type ViewStyle } from 'react-native';
import { radius, toneColors, type Tone } from '@/lib/theme';
import { AppText } from './AppText';

type Props = { label: string; tone?: Tone; icon?: keyof typeof Ionicons.glyphMap; dot?: boolean; testID?: string; style?: ViewStyle };

export function Chip({ label, tone = 'neutral', icon, dot, testID, style }: Props) {
  const c = toneColors[tone];
  return (
    <View testID={testID} style={{ flexDirection: 'row', alignItems: 'center', gap: 5, backgroundColor: c.bg, borderRadius: radius.pill, paddingHorizontal: 9, paddingVertical: 3, alignSelf: 'flex-start', ...style }}>
      {dot && <View style={{ width: 6, height: 6, borderRadius: 3, backgroundColor: c.fg }} />}
      {icon && <Ionicons name={icon} size={12} color={c.fg} />}
      <AppText variant="label" color={c.fg} style={{ fontSize: 12 }}>{label}</AppText>
    </View>
  );
}
