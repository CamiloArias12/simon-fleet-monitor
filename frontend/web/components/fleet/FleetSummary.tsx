// Fleet at a glance: vehicles, how many are reporting and how many are low on fuel.
import { isOnline, useFuelLevel, useIsAdmin, type Vehicle } from '@simon/shared';
import { Fuel, Radio, Truck, type LucideIcon } from 'lucide-react';
import { toneClasses, type Tone } from '@/components/ui/tone';

export function FleetSummary({ vehicles, now }: { vehicles: Vehicle[]; now: number }) {
  const online = vehicles.filter((v) => isOnline(v, now)).length;
  const isAdmin = useIsAdmin();
  const levelOf = useFuelLevel();
  const low = vehicles.filter((v) => levelOf(v) === 'low' || levelOf(v) === 'critical').length;
  return (
    <div className={`grid gap-2 ${isAdmin ? 'grid-cols-3' : 'grid-cols-2'}`}>
      <Metric icon={Truck} label="Vehículos" value={vehicles.length} tone="primary" />
      <Metric icon={Radio} label="En línea" value={online} tone="success" />
      {isAdmin && <Metric icon={Fuel} label="Comb. bajo" value={low} tone={low > 0 ? 'danger' : 'neutral'} />}
    </div>
  );
}

function Metric({ icon: Icon, label, value, tone }: { icon: LucideIcon; label: string; value: number; tone: Tone }) {
  const c = toneClasses[tone];
  return (
    <div className="rounded-2xl bg-surface p-3 shadow-card">
      <div className="flex items-center gap-1.5">
        <span className={`flex size-6 items-center justify-center rounded-md ${c.bg}`}>
          <Icon className={`size-3.5 ${tone === 'neutral' ? 'text-muted' : c.text}`} aria-hidden />
        </span>
        <span className="truncate text-xs text-muted">{label}</span>
      </div>
      <p className="mt-1.5 text-2xl font-bold tracking-tight">{value}</p>
    </div>
  );
}
