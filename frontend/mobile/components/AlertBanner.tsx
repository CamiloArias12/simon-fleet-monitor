// In-app banner for a new or escalated alert; with the app closed the push notification shows it instead.
// The bar under the actions shows how long until it hides on its own.

import Ionicons from '@expo/vector-icons/Ionicons';
import { formatAutonomy, type Alert } from '@simon/shared';
import { useEffect, useState } from 'react';
import { Animated, Easing, Pressable, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { AppText } from '@/components/ui/AppText';
import { colors, radius, space } from '@/lib/theme';

type Props = {
  alert: Alert;
  vehicleName: string;
  plate?: string;
  durationMs: number;
  onOpen: () => void;
  onAcknowledge: () => void;
  onDismiss: () => void;
};

const muted = '#C7D2E8';

export function AlertBanner({ alert, vehicleName, plate, durationMs, onOpen, onAcknowledge, onDismiss }: Props) {
  const insets = useSafeAreaInsets();
  const [enter] = useState(() => new Animated.Value(0));
  const [remaining] = useState(() => new Animated.Value(1));
  const critical = alert.severity === 'critical';
  const acknowledged = alert.acknowledgedAt !== undefined;
  const canAcknowledge = alert.status === 'open' && !acknowledged;
  const detail = [`Quedan ${formatAutonomy(alert.autonomyMinutes)} de autonomía`, plate].filter(Boolean).join(' · ');

  useEffect(() => {
    Animated.spring(enter, { toValue: 1, useNativeDriver: true, friction: 8, tension: 70 }).start();
    Animated.timing(remaining, { toValue: 0, duration: durationMs, easing: Easing.linear, useNativeDriver: true }).start();
  }, [enter, remaining, durationMs]);

  return (
    <Animated.View pointerEvents="box-none"
      style={{
        position: 'absolute', top: insets.top + space.sm, left: space.md, right: space.md,
        opacity: enter,
        transform: [{ translateY: enter.interpolate({ inputRange: [0, 1], outputRange: [-24, 0] }) }],
      }}>
      <View accessibilityRole="alert" accessibilityLiveRegion="assertive" testID="alert-banner"
        style={{ backgroundColor: colors.ink, borderRadius: radius.xl, padding: space.md, gap: space.md,
          shadowColor: colors.ink, shadowOpacity: 0.35, shadowRadius: 20, shadowOffset: { width: 0, height: 12 }, elevation: 10 }}>
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: space.md }}>
          <View style={{ width: 44, height: 44, borderRadius: 14, backgroundColor: critical ? colors.danger : colors.warning,
            alignItems: 'center', justifyContent: 'center' }}>
            <Ionicons name={critical ? 'warning' : 'warning-outline'} size={22} color={colors.white} />
          </View>
          <Pressable onPress={onOpen} style={{ flex: 1, gap: 2 }} accessibilityRole="button" accessibilityHint="Abre las alertas">
            <AppText variant="headline" color={colors.white} numberOfLines={1}>
              {critical ? 'Combustible crítico' : 'Combustible bajo'} · {vehicleName}
            </AppText>
            <AppText variant="label" color={muted} numberOfLines={1}>{detail}</AppText>
          </Pressable>
          <Pressable onPress={onDismiss} accessibilityRole="button" accessibilityLabel="Cerrar aviso" testID="alert-banner-close"
            style={({ pressed }) => ({ width: 44, height: 44, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center',
              backgroundColor: pressed ? '#1E293B' : 'transparent' })}>
            <Ionicons name="close" size={20} color={muted} />
          </Pressable>
        </View>

        {acknowledged ? (
          <View testID="alert-banner-acknowledged" accessibilityLiveRegion="polite"
            style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'center', gap: space.sm, minHeight: 44,
              borderRadius: radius.md, backgroundColor: '#14532D' }}>
            <Ionicons name="checkmark-circle" size={20} color="#86EFAC" />
            <AppText variant="headline" color={colors.white} style={{ fontSize: 14 }}>Alerta reconocida</AppText>
          </View>
        ) : (
        <View style={{ flexDirection: 'row', gap: space.sm }}>
          <Pressable onPress={onOpen} accessibilityRole="button" testID="alert-banner-open"
            style={({ pressed }) => ({ flex: 1, minHeight: 44, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center',
              backgroundColor: pressed ? '#DCE6FF' : colors.white })}>
            <AppText variant="headline" color={colors.ink} style={{ fontSize: 14 }}>Ver alerta</AppText>
          </Pressable>
          {canAcknowledge && (
            <Pressable onPress={onAcknowledge} accessibilityRole="button" testID="alert-banner-ack"
              style={({ pressed }) => ({ flex: 1, minHeight: 44, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center',
                borderWidth: 1, borderColor: '#334155', backgroundColor: pressed ? '#1E293B' : 'transparent' })}>
              <AppText variant="headline" color={colors.white} style={{ fontSize: 14 }}>Reconocer</AppText>
            </Pressable>
          )}
        </View>
        )}

        <View style={{ height: 3, borderRadius: radius.pill, backgroundColor: '#1F2937', overflow: 'hidden' }} aria-hidden>
          <Animated.View style={{ height: 3, backgroundColor: '#3B82F6', transformOrigin: 'left', transform: [{ scaleX: remaining }] }} />
        </View>
      </View>
    </Animated.View>
  );
}
