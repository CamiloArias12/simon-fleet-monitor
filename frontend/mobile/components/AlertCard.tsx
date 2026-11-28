// One fuel alert with its acknowledge action. Without acknowledgedBy (set only by the API) the ack is still queued.

import Ionicons from '@expo/vector-icons/Ionicons';
import { formatAutonomy, formatLiters, timeAgo, type Alert } from '@simon/shared';
import { useRouter } from 'expo-router';
import { Pressable, StyleSheet, View } from 'react-native';
import { AppText } from '@/components/ui/AppText';
import { Chip } from '@/components/ui/Chip';
import { colors, radius, shadow, space, toneColors } from '@/lib/theme';

type Props = { alert: Alert; vehicleName: string; now: number; onAcknowledge: (id: string) => void };

const statusChip = {
  open: { label: 'Abierta', tone: 'danger' },
  acknowledged: { label: 'Reconocida', tone: 'primary' },
  resolved: { label: 'Resuelta', tone: 'success' },
} as const;

export function AlertCard({ alert: a, vehicleName, now, onAcknowledge }: Props) {
  const router = useRouter();
  const critical = a.severity === 'critical';
  const resolved = a.status === 'resolved';
  const pendingSend = a.acknowledgedAt !== undefined && a.acknowledgedBy === undefined;
  const tone = resolved ? toneColors.neutral : critical ? toneColors.danger : toneColors.warning;

  return (
    <View style={[styles.card, resolved && { opacity: 0.7 }]} testID={`alert-${a.id}`}>
      <View style={styles.row}>
        <View style={[styles.icon, { backgroundColor: tone.bg }]}>
          <Ionicons name="warning" size={20} color={tone.fg} />
        </View>
        <View style={{ flex: 1, gap: 6 }}>
          <Pressable onPress={() => router.push({ pathname: '/vehicles/[id]', params: { id: a.vehicleId } })}>
            <AppText variant="headline">{vehicleName}</AppText>
          </Pressable>
          <View style={styles.chips}>
            <Chip label={critical ? 'Crítica' : 'Advertencia'} tone={critical ? 'danger' : 'warning'} />
            <Chip label={statusChip[a.status].label} tone={statusChip[a.status].tone} />
            <AppText variant="caption" color={colors.textSubtle}>{timeAgo(a.createdAt, now)}</AppText>
          </View>
        </View>
      </View>

      <View style={styles.metrics}>
        <Metric icon="time-outline" label="Autonomía" value={formatAutonomy(a.autonomyMinutes)} />
        <Metric icon="water-outline" label="Quedan" value={formatLiters(a.fuelLiters)} />
        <Metric icon="flame-outline" label="Consumo" value={`${a.consumptionLph.toFixed(1)} L/h`} />
      </View>

      {a.acknowledgedAt === undefined && !resolved ? (
        <Pressable onPress={() => onAcknowledge(a.id)} testID={`ack-${a.id}`}
          style={({ pressed }) => [styles.button, pressed && { backgroundColor: colors.primaryPressed }]}>
          <Ionicons name="checkmark" size={18} color={colors.white} />
          <AppText variant="headline" color={colors.white} style={{ fontSize: 15 }}>Reconocer</AppText>
        </Pressable>
      ) : a.acknowledgedAt !== undefined ? (
        <View style={styles.ack}>
          <Ionicons name={pendingSend ? 'cloud-upload-outline' : 'checkmark-done'} size={16} color={colors.textMuted} />
          <AppText variant="label" color={colors.textMuted}>
            {pendingSend ? 'Pendiente de envío (sin conexión)' : `Vista ${timeAgo(a.acknowledgedAt, now)}`}
          </AppText>
        </View>
      ) : null}
    </View>
  );
}

function Metric({ icon, label, value }: { icon: keyof typeof Ionicons.glyphMap; label: string; value: string }) {
  return (
    <View style={{ flex: 1, gap: 2 }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
        <Ionicons name={icon} size={13} color={colors.textMuted} />
        <AppText variant="caption" color={colors.textMuted}>{label}</AppText>
      </View>
      <AppText variant="value">{value}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: space.lg, gap: space.md, ...shadow },
  row: { flexDirection: 'row', gap: space.md, alignItems: 'flex-start' },
  icon: { width: 42, height: 42, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center' },
  chips: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 6 },
  metrics: { flexDirection: 'row', gap: space.sm, paddingTop: space.md, borderTopWidth: 1, borderTopColor: colors.divider },
  button: { flexDirection: 'row', gap: 6, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primary, borderRadius: radius.md, paddingVertical: 11 },
  ack: { flexDirection: 'row', gap: 6, alignItems: 'center' },
});
