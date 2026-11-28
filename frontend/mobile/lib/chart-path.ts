// Pure chart geometry: SVG paths for a time series, broken at data gaps.

import { withGaps, type Point } from '@simon/shared';

export type ChartGeometry = {
  paths: string[];
  areas: string[];
  yTop: number;
  tStart: number;
  tEnd: number;
};

export function chartGeometry(points: Point[], width: number, height: number, yMax?: number): ChartGeometry {
  const series = withGaps(points);
  const values = series.flatMap((p) => (p.value === null ? [] : [p.value]));
  const tStart = series[0]?.t ?? 0;
  const tEnd = series.at(-1)?.t ?? 0;
  const yTop = yMax ?? (Math.max(0, ...values) * 1.1 || 1);

  const x = (t: number) => (tEnd === tStart ? width / 2 : ((t - tStart) / (tEnd - tStart)) * width);
  const y = (v: number) => height - (Math.min(Math.max(v, 0), yTop) / yTop) * height;

  const paths: string[] = [];
  const areas: string[] = [];
  let current: string[] = [];
  let xs: number[] = [];
  const close = () => {
    if (!current.length) return;
    paths.push(current.join(' '));
    areas.push(`${current.join(' ')} L${xs.at(-1)!.toFixed(1)} ${height} L${xs[0]!.toFixed(1)} ${height} Z`);
    current = [];
    xs = [];
  };
  for (const p of series) {
    if (p.value === null) {
      close();
      continue;
    }
    xs.push(x(p.t));
    current.push(`${current.length ? 'L' : 'M'}${x(p.t).toFixed(1)} ${y(p.value).toFixed(1)}`);
  }
  close();

  return { paths, areas, yTop, tStart, tEnd };
}
