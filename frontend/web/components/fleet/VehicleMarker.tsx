// Map marker: a car (brand/car.svg) colored by fuel level, rotated the short way
// (359° → 1° is +2°) because the CSS transition animates the raw angle difference.
import { fuelLevel, type Vehicle } from '@simon/shared';
import { AdvancedMarker } from '@vis.gl/react-google-maps';
import { useState } from 'react';

type Props = { vehicle: Vehicle; selected: boolean; onSelect: (id: string) => void };

export function VehicleMarker({ vehicle, selected, onSelect }: Props) {
  const gps = vehicle.state?.gps;
  const rotation = useShortestRotation(gps?.headingDeg ?? 0);
  if (!gps) return null;
  const size = selected ? 'h-14' : 'h-11';

  return (
    <AdvancedMarker position={{ lat: gps.latitude, lng: gps.longitude }} onClick={() => onSelect(vehicle.id)}
      title={vehicle.name} zIndex={selected ? 10 : 1} anchorLeft="-50%" anchorTop="-50%">
      <div className="flex flex-col items-center">
        {/* eslint-disable-next-line @next/next/no-img-element -- static SVG inside a Google Maps marker, not page content */}
        <img src={`/markers/car-${fuelLevel(vehicle)}.svg`} alt="" draggable={false}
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
