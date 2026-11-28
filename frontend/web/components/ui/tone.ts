// Semantic status colors (same tones as the mobile app).
import { fuelLevel, type Vehicle } from '@simon/shared';

export type Tone = 'neutral' | 'primary' | 'success' | 'warning' | 'danger';

export const toneClasses: Record<Tone, { text: string; bg: string; bar: string }> = {
  neutral: { text: 'text-muted', bg: 'bg-neutral-soft', bar: 'bg-subtle' },
  primary: { text: 'text-primary', bg: 'bg-primary-soft', bar: 'bg-primary' },
  success: { text: 'text-success', bg: 'bg-success-soft', bar: 'bg-success' },
  warning: { text: 'text-warning', bg: 'bg-warning-soft', bar: 'bg-warning' },
  danger: { text: 'text-danger', bg: 'bg-danger-soft', bar: 'bg-danger' },
};

export function fuelTone(v: Vehicle): Tone {
  const level = fuelLevel(v);
  if (level === 'ok') return 'success';
  if (level === 'low') return 'warning';
  if (level === 'critical') return 'danger';
  return 'neutral';
}
