// Design tokens: colors, type, spacing, radii and shadows.

import { fuelLevel, type Vehicle } from '@simon/shared';

export const colors = {
  bg: '#F3F5F9',
  surface: '#FFFFFF',
  surfaceMuted: '#F6F8FB',
  border: '#E4E9F0',
  divider: '#EEF1F6',
  text: '#0B1220',
  textMuted: '#5B6B82',
  textSubtle: '#8D99AD',
  primary: '#2563EB',
  primaryPressed: '#1D4ED8',
  primarySoft: '#E9F0FE',
  ink: '#0B1220',
  success: '#16A34A',
  successSoft: '#E6F6EC',
  warning: '#D97706',
  warningSoft: '#FDF2E1',
  danger: '#DC2626',
  dangerSoft: '#FDECEC',
  neutralSoft: '#EEF1F6',
  white: '#FFFFFF',
};

export const fonts = {
  regular: 'Inter_400Regular',
  medium: 'Inter_500Medium',
  semibold: 'Inter_600SemiBold',
  bold: 'Inter_700Bold',
  mono: 'monospace',
};

export const space = { xs: 4, sm: 8, md: 12, lg: 16, xl: 24, xxl: 32 };
export const radius = { sm: 8, md: 12, lg: 16, xl: 22, pill: 999 };

export const shadow = {
  shadowColor: '#0B1220',
  shadowOpacity: 0.06,
  shadowRadius: 12,
  shadowOffset: { width: 0, height: 4 },
  elevation: 2,
};

export type Tone = 'neutral' | 'primary' | 'success' | 'warning' | 'danger';

export const toneColors: Record<Tone, { fg: string; bg: string }> = {
  neutral: { fg: colors.textMuted, bg: colors.neutralSoft },
  primary: { fg: colors.primary, bg: colors.primarySoft },
  success: { fg: colors.success, bg: colors.successSoft },
  warning: { fg: colors.warning, bg: colors.warningSoft },
  danger: { fg: colors.danger, bg: colors.dangerSoft },
};

export function fuelTone(v: Vehicle): Tone {
  const level = fuelLevel(v);
  if (level === 'ok') return 'success';
  if (level === 'low') return 'warning';
  if (level === 'critical') return 'danger';
  return 'neutral';
}
