// Horizontal fuel gauge colored by level.
import { toneClasses, type Tone } from './tone';

type Props = { percent: number | undefined; tone: Tone; thick?: boolean };

export function FuelBar({ percent, tone, thick }: Props) {
  const pct = Math.max(0, Math.min(100, percent ?? 0));
  return (
    <div role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(pct)}
      className={`overflow-hidden rounded-full bg-neutral-soft ${thick ? 'h-2.5' : 'h-1.5'}`}>
      <div className={`h-full rounded-full transition-[width] duration-700 ${toneClasses[tone].bar}`}
        style={{ width: `${percent === undefined ? 0 : Math.max(pct, 2)}%` }} />
    </div>
  );
}
