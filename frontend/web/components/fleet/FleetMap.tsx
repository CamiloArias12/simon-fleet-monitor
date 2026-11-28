// Live Google map. Google's terms forbid caching the map, so offline a loaded map stays as is
// and a page opened offline shows a notice instead.
import type { Vehicle } from '@simon/shared';
import { APILoadingStatus, APIProvider, Map, useApiLoadingStatus, useMap } from '@vis.gl/react-google-maps';
import { useEffect, useEffectEvent } from 'react';
import { config } from '@/lib/config';
import { MapUnavailable } from './MapUnavailable';
import { VehicleMarker } from './VehicleMarker';

const BOGOTA = { lat: 4.65, lng: -74.08 };

type Props = { vehicles: Vehicle[]; selectedId: string | null; onSelect: (id: string) => void; online: boolean };

export function FleetMap({ vehicles, selectedId, onSelect, online }: Props) {
  if (!config.googleMapsApiKey) {
    return <MapUnavailable reason="Falta NEXT_PUBLIC_GOOGLE_MAPS_API_KEY. La lista muestra la última posición de cada vehículo." />;
  }
  return (
    <APIProvider apiKey={config.googleMapsApiKey}>
      <MapWhenLoaded online={online}>
        <div className="relative h-full w-full">
          <Map mapId={config.googleMapsMapId} defaultCenter={BOGOTA} defaultZoom={11} gestureHandling="greedy" disableDefaultUI
            className="h-full w-full">
            {vehicles.map((v) => (
              <VehicleMarker key={v.id} vehicle={v} selected={v.id === selectedId} onSelect={onSelect} />
            ))}
            <FollowSelected vehicles={vehicles} selectedId={selectedId} />
          </Map>
          {!online && (
            <p role="status" className="pointer-events-none absolute top-3 left-1/2 -translate-x-1/2 rounded-full bg-warning-soft px-3 py-1.5 text-xs font-medium text-warning shadow-float">
              Sin conexión · posiciones guardadas, pueden no ser las actuales
            </p>
          )}
          {online && vehicles.length > 0 && (
            <p className="pointer-events-none absolute top-3 left-3 flex items-center gap-2 rounded-full bg-surface/95 px-3 py-1.5 text-xs font-medium shadow-float">
              <span className="size-2 animate-pulse rounded-full bg-success" /> En vivo · {vehicles.length} vehículos
            </p>
          )}
        </div>
      </MapWhenLoaded>
    </APIProvider>
  );
}

function FollowSelected({ vehicles, selectedId }: { vehicles: Vehicle[]; selectedId: string | null }) {
  const map = useMap();
  const panToSelected = useEffectEvent(() => {
    const gps = vehicles.find((v) => v.id === selectedId)?.state?.gps;
    if (map && gps) map.panTo({ lat: gps.latitude, lng: gps.longitude });
  });
  useEffect(() => {
    panToSelected();
  }, [map, selectedId]);
  return null;
}

function MapWhenLoaded({ online, children }: { online: boolean; children: React.ReactNode }) {
  const status = useApiLoadingStatus();
  if (status === APILoadingStatus.AUTH_FAILURE) return <MapUnavailable reason="La API key de Google Maps fue rechazada (revisa sus restricciones)." />;
  if (status === APILoadingStatus.FAILED) {
    return <MapUnavailable reason={online
      ? 'No se pudo cargar Google Maps. Recarga la página para intentarlo de nuevo.'
      : 'El mapa necesita conexión para cargarse. La lista muestra la última posición conocida de cada vehículo.'} />;
  }
  return <>{children}</>;
}
