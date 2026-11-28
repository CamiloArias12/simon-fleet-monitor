// Banner for offline/cached data and actions waiting to be sent.

import Ionicons from '@expo/vector-icons/Ionicons';
import { timeAgo, useFleetState, useSyncStatus } from '@simon/shared';
import { View } from 'react-native';
import { AppText } from '@/components/ui/AppText';
import { radius, space, toneColors, type Tone } from '@/lib/theme';
import { useNow } from '@/lib/use-now';

export function SyncBanner() {
  const status = useSyncStatus();
  const { lastSyncedAt } = useFleetState();
  const now = useNow();
  const pending = status.pending > 0 ? ` · ${status.pending} acción(es) pendiente(s)` : '';

  if (!status.online) {
    const age = lastSyncedAt ? `datos de ${timeAgo(lastSyncedAt, now)}` : 'sin datos guardados';
    return <Banner tone="warning" icon="cloud-offline-outline">{`Sin conexión · mostrando ${age}${pending}`}</Banner>;
  }
  if (status.socket === 'closed') return <Banner tone="neutral" icon="sync-outline">{`Reconectando en tiempo real…${pending}`}</Banner>;
  if (status.pending > 0) return <Banner tone="primary" icon="cloud-upload-outline">Enviando acciones pendientes…</Banner>;
  return null;
}

function Banner({ tone, icon, children }: { tone: Tone; icon: keyof typeof Ionicons.glyphMap; children: string }) {
  const c = toneColors[tone];
  return (
    <View testID="sync-banner" accessibilityRole="summary"
      style={{ flexDirection: 'row', alignItems: 'center', gap: space.sm, marginHorizontal: space.lg, marginBottom: space.sm,
        paddingVertical: space.sm, paddingHorizontal: space.md, borderRadius: radius.md, backgroundColor: c.bg }}>
      <Ionicons name={icon} size={16} color={c.fg} />
      <AppText variant="label" color={c.fg} style={{ flex: 1 }}>{children}</AppText>
    </View>
  );
}
