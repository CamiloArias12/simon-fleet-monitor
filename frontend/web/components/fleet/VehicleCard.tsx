// One vehicle in the list: identity, status, fuel and key metrics; click to find it on the map.
import { deviceSerials, formatAutonomy, formatLiters, isOnline, timeAgo, useFuelLevel, type Vehicle } from '@simon/shared';
import { ChevronRight, Clock, Gauge, Thermometer, Truck, type LucideIcon } from 'lucide-react';
import Link from 'next/link';
import { Chip } from '@/components/ui/Chip';
import { FuelBar } from '@/components/ui/FuelBar';
import { fuelTone, toneClasses } from '@/components/ui/tone';

type Props = { vehicle: Vehicle; selected: boolean; onSelect: (id: string) => void; now: number };

export function VehicleCard({ vehicle: v, selected, onSelect, now }: Props) {
  const s = v.state;
  const fuel = s?.fuel?.liters;
  const pct = fuel === undefined ? undefined : (fuel / v.tankCapacityLiters) * 100;
  const levelOf = useFuelLevel();
  const tone = fuelTone(levelOf(v));
  const online = isOnline(v, now);
  const estimate = s?.fuelEstimate;

  return (
    <li className={`rounded-2xl bg-surface shadow-card ring-2 transition ${selected ? 'ring-primary' : 'ring-transparent hover:ring-line'}`}>
      <button onClick={() => onSelect(v.id)} aria-pressed={selected} className="w-full space-y-3 p-4 text-left">
        <div className="flex items-center gap-3">
          <span className={`flex size-10 shrink-0 items-center justify-center rounded-xl ${toneClasses[tone].bg}`}>
            <Truck className={`size-5 ${toneClasses[tone].text}`} aria-hidden />
          </span>
          <div className="min-w-0 flex-1">
            <p className="truncate font-semibold">{v.name}</p>
            <p className="truncate font-mono text-xs text-subtle">{v.plate} · {deviceSerials(v)}</p>
          </div>
          {s ? <Chip label={online ? 'En línea' : timeAgo(s.lastSeenAt, now)} tone={online ? 'success' : 'neutral'} dot /> : <Chip label="Sin datos" />}
        </div>

        <div className="space-y-1.5">
          <div className="flex items-baseline justify-between text-sm">
            <span className="text-muted">Combustible</span>
            <span className="font-semibold">
              {fuel === undefined ? '—' : formatLiters(fuel)}
              {pct !== undefined && <span className={`ml-1.5 text-xs ${toneClasses[tone].text}`}>{Math.round(pct)}%</span>}
            </span>
          </div>
          <FuelBar percent={pct} tone={tone} />
        </div>

        <div className="flex items-center gap-4 border-t border-divider pt-3 text-sm">
          <Metric icon={Gauge} value={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : '—'} />
          <Metric icon={Thermometer} value={s?.temperature ? `${Math.round(s.temperature.celsius)} °C` : '—'} />
          {estimate && <Metric icon={Clock} value={estimate.confident ? formatAutonomy(estimate.autonomyMinutes) : 'Calculando…'} />}
        </div>
      </button>
      <Link href={`/vehicles/${v.id}`}
        className="flex items-center justify-between border-t border-divider px-4 py-2.5 text-sm font-medium text-primary hover:bg-surface-muted rounded-b-2xl">
        Ver historial <ChevronRight className="size-4" />
      </Link>
    </li>
  );
}

function Metric({ icon: Icon, value }: { icon: LucideIcon; value: string }) {
  return (
    <span className="flex items-center gap-1.5 font-medium">
      <Icon className="size-4 text-muted" aria-hidden /> {value}
    </span>
  );
}
