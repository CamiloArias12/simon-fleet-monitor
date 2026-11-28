// Small status pill.
import type { LucideIcon } from 'lucide-react';
import { toneClasses, type Tone } from './tone';

type Props = { label: string; tone?: Tone; icon?: LucideIcon; dot?: boolean };

export function Chip({ label, tone = 'neutral', icon: Icon, dot }: Props) {
  const c = toneClasses[tone];
  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap ${c.bg} ${c.text}`}>
      {dot && <span className={`size-1.5 rounded-full ${c.bar}`} />}
      {Icon && <Icon className="size-3.5" aria-hidden />}
      {label}
    </span>
  );
}
