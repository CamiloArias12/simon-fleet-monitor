// Vehicle detail. The server's history renders right away and is saved offline; the newer of
// server and cached series wins, so each range still shows without a connection.
'use client';

import { deviceSerials, formatAutonomy, formatLiters, isOnline, timeAgo, useFleetState, useFuelLevel, useFleetStore, useVehicle, type Point } from '@simon/shared';
import { Activity, ArrowLeft, Clock, Gauge, Navigation, Thermometer, Truck } from 'lucide-react';
import Link from 'next/link';
import { Chip } from '@/components/ui/Chip';
import { FuelBar } from '@/components/ui/FuelBar';
import { StatTile } from '@/components/ui/StatTile';
import { fuelTone, toneClasses } from '@/components/ui/tone';
import { useEffect, useMemo } from 'react';
import { historyCacheKey, RANGES, type Range } from '@/lib/fleet/ranges';
import type { HistorySnapshot } from '@/lib/server/fleet';
import { useNow } from '@/lib/use-now';
import { TimeSeriesChart } from './TimeSeriesChart';

type Props = { id: string; range: Range; history: HistorySnapshot | null };

export function VehicleDetail({ id, range, history }: Props) {
  const store = useFleetStore();
  const vehicle = useVehicle(id);
  const levelOf = useFuelLevel();
  const now = useNow();
  const key = historyCacheKey(id, range);

  useEffect(() => {
    if (history) store.dispatch({ type: 'history/loaded', key, data: history.data, at: history.at });
  }, [store, key, history]);

  const cached = useFleetState().history[key];
  const fromServer = history ? { data: history.data, fetchedAt: history.at } : undefined;
  const entry = !cached || (fromServer && Date.parse(fromServer.fetchedAt) > Date.parse(cached.fetchedAt)) ? fromServer : cached;
  const data = entry?.data;
  const fetchedAt = entry?.fetchedAt;

  const speed = useMemo<Point[]>(() => (data?.gps ?? []).map((p) => ({ t: Date.parse(p.recordedAt), value: p.speedKmh })), [data]);
  const fuel = useMemo<Point[]>(() => (data?.fuel ?? []).map((p) => ({ t: Date.parse(p.recordedAt), value: p.liters })), [data]);

  if (!vehicle) {
    return (
      <div className="flex h-full flex-col items-center justify-center gap-3 text-muted">
        <Truck className="size-8 text-subtle" />
        <p>Vehículo no encontrado.</p>
        <Link href="/" className="text-sm font-medium text-primary">Volver al mapa</Link>
      </div>
    );
  }
  const s = vehicle.state;
  const estimate = s?.fuelEstimate;
  const liters = s?.fuel?.liters;
  const pct = liters === undefined ? undefined : (liters / vehicle.tankCapacityLiters) * 100;
  const tone = fuelTone(levelOf(vehicle));
  const online = isOnline(vehicle, now);

  return (
    <div className="mx-auto max-w-5xl space-y-6 p-4 md:p-8">
      <Link href="/" className="inline-flex items-center gap-1.5 text-sm font-medium text-muted hover:text-ink">
        <ArrowLeft className="size-4" /> Mapa
      </Link>

      <section className="grid gap-6 rounded-3xl bg-surface p-6 shadow-card md:grid-cols-[1fr_1.2fr] md:p-8">
        <div className="space-y-3">
          <div className="flex items-center gap-3">
            <span className={`flex size-12 items-center justify-center rounded-2xl ${toneClasses[tone].bg}`}>
              <Truck className={`size-6 ${toneClasses[tone].text}`} />
            </span>
            <div>
              <h1 className="text-2xl font-bold tracking-tight">{vehicle.name}</h1>
              <p className="font-mono text-xs text-subtle">{deviceSerials(vehicle)}</p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="rounded-md border-2 border-ink bg-[#ffd84d] px-2 py-0.5 font-mono text-sm font-bold tracking-widest">{vehicle.plate}</span>
            {s ? <Chip label={online ? 'En línea' : `Visto ${timeAgo(s.lastSeenAt, now)}`} tone={online ? 'success' : 'neutral'} dot /> : <Chip label="Sin datos" />}
          </div>
        </div>
        <div className="space-y-3 self-center">
          <p className="text-sm font-medium text-muted">Combustible</p>
          <div className="flex items-baseline gap-3">
            <span className={`text-5xl font-bold tracking-tight ${toneClasses[tone].text}`}>{pct === undefined ? '—' : `${Math.round(pct)}%`}</span>
            <span className="text-sm text-muted">{liters === undefined ? '' : `${formatLiters(liters)} de ${vehicle.tankCapacityLiters} L`}</span>
          </div>
          <FuelBar percent={pct} tone={tone} thick />
        </div>
      </section>

      <section className="grid grid-cols-2 gap-3 md:grid-cols-4">
        <StatTile icon={Gauge} label="Velocidad" value={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : '—'} tone="primary" />
        <StatTile icon={Thermometer} label="Temperatura" value={s?.temperature ? `${Math.round(s.temperature.celsius)} °C` : '—'} tone="warning" />
        {estimate ? (
          <StatTile icon={Clock} label="Autonomía" tone={tone}
            value={estimate.confident ? formatAutonomy(estimate.autonomyMinutes) : 'Calculando…'}
            hint={estimate.confident ? `${estimate.consumptionLph.toFixed(1)} L/h` : 'Pocos datos todavía'} />
        ) : (
          <StatTile icon={Activity} label="Última señal" value={s ? timeAgo(s.lastSeenAt, now) : '—'} />
        )}
        <StatTile icon={Navigation} label="Rumbo" value={s?.gps?.headingDeg !== undefined ? `${Math.round(s.gps.headingDeg)}°` : '—'} />
      </section>

      <section className="space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="text-[11px] font-semibold tracking-wider text-subtle uppercase">Historial</h2>
          <div className="flex rounded-xl bg-neutral-soft p-1" role="group" aria-label="Rango">
            {(Object.keys(RANGES) as Range[]).map((r) => (
              <Link key={r} href={`/vehicles/${id}?range=${r}`} replace scroll={false} aria-current={range === r ? 'page' : undefined}
                className={`rounded-lg px-4 py-1.5 text-sm font-medium transition ${range === r ? 'bg-surface text-ink shadow-card' : 'text-muted hover:text-ink'}`}>
                {r}
              </Link>
            ))}
          </div>
        </div>
        <div className="grid gap-4 lg:grid-cols-2">
          <TimeSeriesChart title="Velocidad" unit="km/h" points={speed} color="#2563eb"
            current={s?.gps ? `${Math.round(s.gps.speedKmh)} km/h` : undefined} />
          <TimeSeriesChart title="Combustible" unit="L" points={fuel} color="#16a34a" yMax={vehicle.tankCapacityLiters}
            current={liters === undefined ? undefined : formatLiters(liters)} />
        </div>
        <p className="text-center text-xs text-subtle">
          {fetchedAt ? `Historial actualizado ${timeAgo(fetchedAt, now)}` : 'Cargando historial…'}
        </p>
      </section>
    </div>
  );
}
