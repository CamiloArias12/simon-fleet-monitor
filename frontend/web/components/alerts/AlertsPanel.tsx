// Alerts panel fed by the offline store. Admin-only: proxy.ts sends viewers away and the API answers 403.
'use client';

import { selectActiveAlerts, useFleetState, useFleetSync } from '@simon/shared';
import { BellOff } from 'lucide-react';
import { useMemo, useState } from 'react';
import { AlertCard } from './AlertCard';
import { useNow } from '@/lib/use-now';

type Filter = 'active' | 'all';

export function AlertsPanel() {
  const sync = useFleetSync();
  const { alerts, vehicles } = useFleetState();
  const now = useNow();
  const [filter, setFilter] = useState<Filter>('active');

  const active = useMemo(() => selectActiveAlerts(alerts), [alerts]);
  const shown = filter === 'active' ? active : alerts;
  const critical = active.filter((a) => a.severity === 'critical').length;
  const nameOf = (id: string) => vehicles.find((v) => v.id === id)?.name ?? 'Vehículo';

  return (
    <div className="h-full overflow-y-auto">
      <div className="mx-auto max-w-3xl space-y-6 p-4 md:p-8">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">Alertas de combustible</h1>
            <p className="mt-1 text-sm text-muted">
              {active.length === 0 ? 'Ninguna alerta activa.' : `${active.length} activa(s)${critical ? ` · ${critical} crítica(s)` : ''}`}
            </p>
          </div>
          <div className="flex rounded-xl bg-neutral-soft p-1" role="group" aria-label="Filtro">
            {(['active', 'all'] as const).map((f) => (
              <button key={f} onClick={() => setFilter(f)} aria-pressed={filter === f}
                className={`rounded-lg px-4 py-1.5 text-sm font-medium transition ${filter === f ? 'bg-surface text-ink shadow-card' : 'text-muted hover:text-ink'}`}>
                {f === 'active' ? `Activas (${active.length})` : `Todas (${alerts.length})`}
              </button>
            ))}
          </div>
        </div>

        {shown.length === 0 ? (
          <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line bg-surface p-12 text-center">
            <span className="flex size-11 items-center justify-center rounded-xl bg-success-soft text-success"><BellOff className="size-5" /></span>
            <p className="font-medium">{filter === 'active' ? 'No hay alertas activas' : 'No hay alertas registradas'}</p>
            <p className="text-sm text-muted">Las alertas aparecen cuando a un vehículo le queda menos de 1 hora de combustible.</p>
          </div>
        ) : (
          <ul className="space-y-3">
            {shown.map((a) => (
              <AlertCard key={a.id} alert={a} vehicleName={nameOf(a.vehicleId)} now={now}
                onAcknowledge={(id) => void sync?.acknowledgeAlert(id)} />
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
