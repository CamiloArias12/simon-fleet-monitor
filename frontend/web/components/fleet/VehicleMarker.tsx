// Map marker: a car (brand/car.svg) colored by fuel level that glides to each new GPS point over one reporting
// interval (big jumps, like a resync, snap) and rotates the short way (359° → 1° is +2°) for the CSS transition.
import { useFuelLevel, type Vehicle } from '@simon/shared';
import { AdvancedMarker } from '@vis.gl/react-google-maps';
import { useEffect, useRef, useState } from 'react';

type Props = { vehicle: Vehicle; selected: boolean; onSelect: (id: string) => void };

export function VehicleMarker({ vehicle, selected, onSelect }: Props) {
  const gps = vehicle.state?.gps;
  const rotation = useShortestRotation(gps?.headingDeg ?? 0);
  const position = useGlidePosition(gps?.latitude ?? 0, gps?.longitude ?? 0);
  const levelOf = useFuelLevel();
  if (!gps) return null;
  const size = selected ? 'h-14' : 'h-11';

  return (
    <AdvancedMarker position={position} onClick={() => onSelect(vehicle.id)}
      title={vehicle.name} zIndex={selected ? 10 : 1} anchorLeft="-50%" anchorTop="-50%">
      <div className="flex flex-col items-center">
        {/* eslint-disable-next-line @next/next/no-img-element -- static SVG inside a Google Maps marker, not page content */}
        <img src={`/markers/car-${levelOf(vehicle)}.svg`} alt="" draggable={false}
          className={`${size} w-auto transition-transform duration-500 ${selected ? 'drop-shadow-lg' : 'drop-shadow'}`}
          style={{ transform: `rotate(${rotation}deg)` }} />
        <span className={`mt-1 rounded px-1.5 text-xs font-medium shadow-sm ${selected ? 'bg-ink text-white' : 'bg-white/90'}`}>
          {vehicle.name}
        </span>
      </div>
    </AdvancedMarker>
  );
}

function useShortestRotation(heading: number): number {
  const [angle, setAngle] = useState(heading);
  const [lastHeading, setLastHeading] = useState(heading);
  if (heading !== lastHeading) {
    setLastHeading(heading);
    setAngle(angle + ((((heading - angle) % 360) + 540) % 360 - 180));
  }
  return angle;
}

const GLIDE_MS = 2000;
const SNAP_DEGREES = 0.02;

type LatLng = { lat: number; lng: number };

function useGlidePosition(lat: number, lng: number): LatLng {
  const [shown, setShown] = useState<LatLng>({ lat, lng });
  const shownRef = useRef(shown);

  useEffect(() => {
    const from = shownRef.current;
    const far = Math.abs(lat - from.lat) + Math.abs(lng - from.lng) > SNAP_DEGREES;
    const start = performance.now();
    let frame = requestAnimationFrame(function step(time) {
      const k = far ? 1 : Math.min(1, (time - start) / GLIDE_MS);
      const next = { lat: from.lat + (lat - from.lat) * k, lng: from.lng + (lng - from.lng) * k };
      shownRef.current = next;
      setShown(next);
      if (k < 1) frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, [lat, lng]);

  return shown;
}
