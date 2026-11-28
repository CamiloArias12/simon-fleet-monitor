// Time series helpers: silences over 5 min become gaps instead of a line pretending there was data.
export type Point = { t: number; value: number | null };

const GAP_MS = 5 * 60_000;

export function withGaps(points: Point[]): Point[] {
  const out: Point[] = [];
  for (const [i, p] of points.entries()) {
    const prev = points[i - 1];
    if (prev && p.t - prev.t > GAP_MS) out.push({ t: (prev.t + p.t) / 2, value: null });
    out.push(p);
  }
  return out;
}
