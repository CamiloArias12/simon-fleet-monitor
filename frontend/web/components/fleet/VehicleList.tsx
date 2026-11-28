// Vehicle list with the fleet summary.
import type { Vehicle } from '@simon/shared';
import { useNow } from '@/lib/use-now';
import { FleetSummary } from './FleetSummary';
import { VehicleCard } from './VehicleCard';

type Props = { vehicles: Vehicle[]; selectedId: string | null; onSelect: (id: string) => void };

export function VehicleList({ vehicles, selectedId, onSelect }: Props) {
  const now = useNow();
  if (vehicles.length === 0) {
    return <p className="p-6 text-sm text-muted">No hay vehículos para mostrar todavía.</p>;
  }
  return (
    <div className="space-y-4 p-4">
      <FleetSummary vehicles={vehicles} now={now} />
      <p className="px-1 text-[11px] font-semibold tracking-wider text-subtle uppercase">Vehículos</p>
      <ul className="space-y-3">
        {vehicles.map((v) => (
          <VehicleCard key={v.id} vehicle={v} selected={v.id === selectedId} onSelect={onSelect} now={now} />
        ))}
      </ul>
    </div>
  );
}
