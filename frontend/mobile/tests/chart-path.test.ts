// Tests for the chart geometry.

import { describe, expect, it } from 'vitest';
import { chartGeometry } from '../lib/chart-path';

const min = 60_000;

describe('chartGeometry', () => {
  it('maps time to x and value to y (0 at the bottom)', () => {
    const g = chartGeometry([{ t: 0, value: 0 }, { t: min, value: 50 }], 100, 100, 100);
    expect(g.paths).toEqual(['M0.0 100.0 L100.0 50.0']);
    expect(g.areas).toEqual(['M0.0 100.0 L100.0 50.0 L100.0 100 L0.0 100 Z']);
    expect(g.yTop).toBe(100);
  });

  it('breaks the line on a gap longer than 5 minutes', () => {
    const g = chartGeometry([{ t: 0, value: 1 }, { t: min, value: 2 }, { t: 30 * min, value: 3 }], 100, 50);
    expect(g.paths).toHaveLength(2);
  });

  it('without yMax, leaves 10 % of room above the highest value', () => {
    expect(chartGeometry([{ t: 0, value: 50 }, { t: min, value: 100 }], 100, 100).yTop).toBeCloseTo(110);
  });

  it('handles an empty series and a single point', () => {
    expect(chartGeometry([], 100, 100).paths).toEqual([]);
    expect(chartGeometry([{ t: 5, value: 1 }], 100, 100).paths).toEqual(['M50.0 9.1']);
  });
});
