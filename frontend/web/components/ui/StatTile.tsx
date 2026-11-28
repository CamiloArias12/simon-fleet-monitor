// A metric with its icon.
import type { LucideIcon } from 'lucide-react';
import { toneClasses, type Tone } from './tone';

type Props = { icon: LucideIcon; label: string; value: string; hint?: string; tone?: Tone };

export function StatTile({ icon: Icon, label, value, hint, tone = 'neutral' }: Props) {
  const c = toneClasses[tone];
  return (
    <div className="rounded-2xl border border-line bg-surface p-4">
      <div className={`flex size-8 items-center justify-center rounded-lg ${c.bg}`}>
        <Icon className={`size-4 ${tone === 'neutral' ? 'text-muted' : c.text}`} aria-hidden />
      </div>
      <p className="mt-3 text-xs text-muted">{label}</p>
      <p className="text-lg font-semibold tracking-tight">{value}</p>
      {hint && <p className="text-xs text-subtle">{hint}</p>}
    </div>
  );
}
