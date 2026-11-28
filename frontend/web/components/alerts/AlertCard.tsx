// One alert. Without acknowledgedBy (only the API sets it) a local acknowledgement is still queued.
import { formatAutonomy, formatLiters, timeAgo, type Alert } from '@simon/shared';
import { Check, Clock, CloudUpload, Flame, Fuel, TriangleAlert, type LucideIcon } from 'lucide-react';
import Link from 'next/link';
import { Chip } from '@/components/ui/Chip';

type Props = { alert: Alert; vehicleName: string; now: number; onAcknowledge: (id: string) => void };

const statusChip = {
  open: { label: 'Abierta', tone: 'danger' },
  acknowledged: { label: 'Reconocida', tone: 'primary' },
  resolved: { label: 'Resuelta', tone: 'success' },
} as const;

export function AlertCard({ alert: a, vehicleName, now, onAcknowledge }: Props) {
  const critical = a.severity === 'critical';
  const resolved = a.status === 'resolved';
  const pendingSend = a.acknowledgedAt !== undefined && a.acknowledgedBy === undefined;

  return (
    <li className={`flex gap-4 rounded-2xl bg-surface p-5 shadow-card ${resolved ? 'opacity-70' : ''}`}>
      <span className={`flex size-11 shrink-0 items-center justify-center rounded-xl ${resolved ? 'bg-neutral-soft text-muted' : critical ? 'bg-danger-soft text-danger' : 'bg-warning-soft text-warning'}`}>
        <TriangleAlert className="size-5" />
      </span>
      <div className="min-w-0 flex-1 space-y-2">
        <div className="flex flex-wrap items-center gap-2">
          <Link href={`/vehicles/${a.vehicleId}`} className="font-semibold hover:underline">{vehicleName}</Link>
          <Chip label={critical ? 'Crítica' : 'Advertencia'} tone={critical ? 'danger' : 'warning'} />
          <Chip label={statusChip[a.status].label} tone={statusChip[a.status].tone} />
          <span className="text-xs text-subtle">{timeAgo(a.createdAt, now)}</span>
        </div>
        <div className="flex flex-wrap gap-x-5 gap-y-1 text-sm">
          <Metric icon={Clock} label="Autonomía" value={formatAutonomy(a.autonomyMinutes)} />
          <Metric icon={Fuel} label="Quedan" value={formatLiters(a.fuelLiters)} />
          <Metric icon={Flame} label="Consumo" value={`${a.consumptionLph.toFixed(1)} L/h`} />
        </div>
      </div>
      <div className="flex shrink-0 items-start">
        {a.acknowledgedAt === undefined && !resolved ? (
          <button onClick={() => onAcknowledge(a.id)}
            className="flex items-center gap-1.5 rounded-xl bg-primary px-3.5 py-2 text-sm font-semibold text-white shadow-card transition hover:bg-primary-strong">
            <Check className="size-4" /> Reconocer
          </button>
        ) : a.acknowledgedAt !== undefined ? (
          <span className="flex items-center gap-1.5 text-xs text-muted">
            {pendingSend ? <><CloudUpload className="size-3.5" /> Pendiente de envío</> : <><Check className="size-3.5" /> Vista {timeAgo(a.acknowledgedAt, now)}</>}
          </span>
        ) : null}
      </div>
    </li>
  );
}

function Metric({ icon: Icon, label, value }: { icon: LucideIcon; label: string; value: string }) {
  return (
    <span className="flex items-center gap-1.5 text-muted">
      <Icon className="size-4" aria-hidden /> {label} <span className="font-semibold text-ink">{value}</span>
    </span>
  );
}
