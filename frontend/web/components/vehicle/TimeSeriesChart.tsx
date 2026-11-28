// One sensor series over time, with its current value.
import { withGaps, type Point } from '@simon/shared';
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

type Props = { title: string; unit: string; points: Point[]; color: string; yMax?: number; current?: string };

const time = (t: number) => new Date(t).toLocaleTimeString('es-CO', { hour: '2-digit', minute: '2-digit' });

export function TimeSeriesChart({ title, unit, points, color, yMax, current }: Props) {
  const gradient = `fill-${title}`;
  return (
    <section className="rounded-2xl bg-surface p-5 shadow-card">
      <div className="mb-4 flex items-end justify-between">
        <div>
          <h3 className="text-sm font-medium text-muted">{title}</h3>
          {current && <p className="text-xl font-semibold tracking-tight">{current}</p>}
        </div>
        <span className="text-xs text-subtle">{points.length} lecturas</span>
      </div>
      {points.length === 0 ? (
        <p className="flex h-56 items-center justify-center text-sm text-subtle">Sin datos en este rango</p>
      ) : (
        <div className="h-56">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={withGaps(points)} margin={{ top: 5, right: 4, bottom: 0, left: -12 }}>
              <defs>
                <linearGradient id={gradient} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor={color} stopOpacity={0.22} />
                  <stop offset="100%" stopColor={color} stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid stroke="#eef1f6" strokeDasharray="4 4" vertical={false} />
              <XAxis dataKey="t" type="number" domain={['dataMin', 'dataMax']} tickFormatter={time}
                tick={{ fontSize: 11, fill: '#8d99ad' }} axisLine={false} tickLine={false} minTickGap={40} />
              <YAxis domain={[0, yMax ?? 'auto']} tick={{ fontSize: 11, fill: '#8d99ad' }} axisLine={false} tickLine={false}
                unit={` ${unit}`} width={64} />
              <Tooltip labelFormatter={(t) => time(Number(t))} formatter={(v) => [`${Number(v).toFixed(1)} ${unit}`, title]}
                contentStyle={{ borderRadius: 12, border: '1px solid #e4e9f0', boxShadow: '0 8px 24px rgb(11 18 32 / 0.12)', fontSize: 12 }} />
              <Area type="monotone" dataKey="value" stroke={color} strokeWidth={2} fill={`url(#${gradient})`}
                connectNulls={false} isAnimationActive={false} />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      )}
    </section>
  );
}
