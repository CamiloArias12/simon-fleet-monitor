// Map marker: a native image on Android (the map rotates it itself). On iOS the image prop renders nothing with the
// new architecture and icon only takes bundled images (not Metro's in dev), so the car is a child Image rotated by
// style inside a square as wide as its diagonal, so no angle gets clipped.

import { useFuelLevel, type FuelLevel, type Vehicle } from '@simon/shared';
import { Image, Platform, View } from 'react-native';
import { Marker } from 'react-native-maps';

type Props = { vehicle: Vehicle; selected: boolean; onSelect: (id: string) => void };

const CARS: Record<FuelLevel, { normal: number; selected: number }> = {
  ok: { normal: require('@/assets/markers/car-ok.png'), selected: require('@/assets/markers/car-ok-selected.png') },
  low: { normal: require('@/assets/markers/car-low.png'), selected: require('@/assets/markers/car-low-selected.png') },
  critical: { normal: require('@/assets/markers/car-critical.png'), selected: require('@/assets/markers/car-critical-selected.png') },
  unknown: { normal: require('@/assets/markers/car-unknown.png'), selected: require('@/assets/markers/car-unknown-selected.png') },
};

const CHILD_SIZE = { normal: { width: 26, height: 41 }, selected: { width: 33, height: 52 } };
const boxSide = ({ width, height }: { width: number; height: number }) => Math.ceil(Math.hypot(width, height));

export function VehicleMarker({ vehicle: v, selected, onSelect }: Props) {
  const gps = v.state?.gps;
  if (!gps) return null;
  const levelOf = useFuelLevel();
  const car = CARS[levelOf(v)];
  const source = selected ? car.selected : car.normal;
  const heading = gps.headingDeg ?? 0;
  const common = {
    coordinate: { latitude: gps.latitude, longitude: gps.longitude },
    anchor: { x: 0.5, y: 0.5 },
    zIndex: selected ? 10 : 1,
    onPress: () => onSelect(v.id),
    testID: `marker-${v.plate}`,
  };

  if (Platform.OS === 'android') {
    return <Marker {...common} image={source} rotation={heading} flat />;
  }

  const size = selected ? CHILD_SIZE.selected : CHILD_SIZE.normal;
  const side = boxSide(size);
  return (
    <Marker {...common}>
      <View style={{ width: side, height: side, alignItems: 'center', justifyContent: 'center' }}>
        <Image source={source} style={[size, { transform: [{ rotate: `${heading}deg` }] }]} />
      </View>
    </Marker>
  );
}
