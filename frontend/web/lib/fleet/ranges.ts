// History ranges (?range=) and their offline cache keys.
export const RANGES = { '1h': 3_600_000, '6h': 21_600_000, '24h': 86_400_000 } as const;

export type Range = keyof typeof RANGES;

export function parseRange(value: string | string[] | undefined): Range {
  return typeof value === 'string' && value in RANGES ? (value as Range) : '1h';
}

export const historyCacheKey = (vehicleId: string, range: Range) => `${vehicleId}|${range}`;
