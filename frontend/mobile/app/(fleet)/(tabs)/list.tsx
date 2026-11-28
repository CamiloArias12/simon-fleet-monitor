// Vehicle list with live state; also the fallback when the map is not available.

import { useVehicles } from '@simon/shared';
import { FlatList, View } from 'react-native';
import { FleetSummary } from '@/components/FleetSummary';
import { SyncBanner } from '@/components/SyncBanner';
import { VehicleCard } from '@/components/VehicleCard';
import { AppText } from '@/components/ui/AppText';
import { colors, space } from '@/lib/theme';
import { useNow } from '@/lib/use-now';

export default function ListScreen() {
  const vehicles = useVehicles();
  const now = useNow();

  return (
    <View style={{ flex: 1, backgroundColor: colors.bg }}>
      <SyncBanner />
      <FlatList
        data={vehicles}
        keyExtractor={(v) => v.id}
        renderItem={({ item }) => <VehicleCard vehicle={item} now={now} />}
        contentContainerStyle={{ padding: space.lg, paddingTop: space.xs, gap: space.md }}
        ListHeaderComponent={
          vehicles.length > 0 ? (
            <View style={{ gap: space.lg, marginBottom: space.xs }}>
              <FleetSummary vehicles={vehicles} now={now} />
              <AppText variant="overline" color={colors.textSubtle}>Vehículos</AppText>
            </View>
          ) : undefined
        }
        ListEmptyComponent={<AppText color={colors.textMuted} style={{ textAlign: 'center', marginTop: 40 }}>Cargando vehículos…</AppText>}
        testID="vehicle-list"
      />
    </View>
  );
}
