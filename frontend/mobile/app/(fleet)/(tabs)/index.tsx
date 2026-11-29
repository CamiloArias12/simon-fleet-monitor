// Live map of the fleet: Google Maps with its key, Apple Maps on iOS without one. Android also fires the map's onPress
// on a marker tap, so marker-press is ignored there.

import Ionicons from '@expo/vector-icons/Ionicons';
import { isOnline, useFuelLevel, useIsAdmin, useSyncStatus, useVehicles } from '@simon/shared';
import { useRef, useState } from 'react';
import { Platform, StyleSheet, View } from 'react-native';
import MapView, { PROVIDER_GOOGLE } from 'react-native-maps';
import { SyncBanner } from '@/components/SyncBanner';
import { VehicleCard } from '@/components/VehicleCard';
import { VehicleMarker } from '@/components/VehicleMarker';
import { AppText } from '@/components/ui/AppText';
import { Chip } from '@/components/ui/Chip';
import { IconButton } from '@/components/ui/IconButton';
import { config } from '@/lib/config';
import { colors, radius, shadow, space } from '@/lib/theme';
import { useNow } from '@/lib/use-now';

const BOGOTA = { latitude: 4.65, longitude: -74.08, latitudeDelta: 0.25, longitudeDelta: 0.25 };

export default function MapScreen() {
  const vehicles = useVehicles();
  const isAdmin = useIsAdmin();
  const levelOf = useFuelLevel();
  const { online } = useSyncStatus();
  const now = useNow();
  const map = useRef<MapView>(null);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const selected = vehicles.find((v) => v.id === selectedId);

  if (!config.googleMapsEnabled && Platform.OS === 'android') {
    return (
      <View style={{ flex: 1, backgroundColor: colors.bg }}>
        <SyncBanner />
        <View style={styles.notice} testID="map-unavailable">
          <View style={styles.noticeIcon}><Ionicons name="map-outline" size={22} color={colors.textMuted} /></View>
          <AppText variant="headline">Mapa no disponible</AppText>
          <AppText variant="label" color={colors.textMuted} style={{ textAlign: 'center' }}>
            Falta GOOGLE_MAPS_ANDROID_API_KEY en mobile/.env (y recompilar). La pestaña Flota muestra la última posición de cada vehículo.
          </AppText>
        </View>
      </View>
    );
  }

  const reporting = vehicles.filter((v) => isOnline(v, now)).length;
  const lowFuel = isAdmin ? vehicles.filter((v) => ['low', 'critical'].includes(levelOf(v))).length : 0;
  const recenter = () => map.current?.animateToRegion(BOGOTA, 400);

  return (
    <View style={{ flex: 1, backgroundColor: colors.bg }}>
      <SyncBanner />
      <View style={{ flex: 1 }}>
        <MapView
          ref={map}
          provider={config.googleMapsEnabled ? PROVIDER_GOOGLE : undefined}
          style={StyleSheet.absoluteFill}
          initialRegion={BOGOTA}
          onPress={(e) => {
            if (e.nativeEvent.action !== 'marker-press') setSelectedId(null);
          }}
          toolbarEnabled={false}
          showsCompass={false}
          testID="fleet-map"
        >
          {vehicles.map((v) => (
            <VehicleMarker key={v.id} vehicle={v} selected={v.id === selectedId} onSelect={setSelectedId} />
          ))}
        </MapView>

        <View style={styles.topBar} pointerEvents="box-none">
          <View style={styles.summary}>
            <Chip label={`${reporting}/${vehicles.length} en línea`} tone="success" dot />
            {lowFuel > 0 && <Chip label={`${lowFuel} con combustible bajo`} tone="danger" icon="water" />}
            {!online && <Chip label="Posiciones guardadas" tone="warning" icon="cloud-offline-outline" />}
          </View>
          <View style={styles.fab}><IconButton icon="locate-outline" label="Centrar mapa" onPress={recenter} color={colors.text} /></View>
        </View>

        {selected && (
          <View style={styles.sheet}>
            <VehicleCard vehicle={selected} now={now} />
            <View style={styles.close}><IconButton icon="close" label="Cerrar" onPress={() => setSelectedId(null)} /></View>
          </View>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  notice: { margin: space.lg, padding: space.xl, borderRadius: radius.xl, backgroundColor: colors.surface, alignItems: 'center', gap: space.sm, ...shadow },
  noticeIcon: { width: 44, height: 44, borderRadius: radius.md, backgroundColor: colors.neutralSoft, alignItems: 'center', justifyContent: 'center', marginBottom: space.xs },
  topBar: { position: 'absolute', top: space.md, left: space.lg, right: space.lg, flexDirection: 'row', alignItems: 'flex-start', gap: space.sm },
  summary: { flex: 1, flexDirection: 'row', flexWrap: 'wrap', gap: 6, backgroundColor: colors.surface, borderRadius: radius.lg, padding: space.sm, ...shadow },
  fab: { backgroundColor: colors.surface, borderRadius: radius.pill, padding: 2, ...shadow },
  sheet: { position: 'absolute', left: space.lg, right: space.lg, bottom: space.lg },
  close: { position: 'absolute', top: -14, right: -6, backgroundColor: colors.surface, borderRadius: radius.pill, ...shadow },
});
