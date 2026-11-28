// Round icon-only button.

import Ionicons from '@expo/vector-icons/Ionicons';
import { Pressable } from 'react-native';
import { colors, radius } from '@/lib/theme';

type Props = {
  icon: keyof typeof Ionicons.glyphMap;
  onPress: () => void;
  label: string;
  color?: string;
  testID?: string;
};

export function IconButton({ icon, onPress, label, color = colors.textMuted, testID }: Props) {
  return (
    <Pressable onPress={onPress} accessibilityRole="button" accessibilityLabel={label} testID={testID} hitSlop={8}
      style={({ pressed }) => ({ width: 38, height: 38, borderRadius: radius.pill, alignItems: 'center', justifyContent: 'center',
        backgroundColor: pressed ? colors.neutralSoft : 'transparent' })}>
      <Ionicons name={icon} size={21} color={color} />
    </Pressable>
  );
}
