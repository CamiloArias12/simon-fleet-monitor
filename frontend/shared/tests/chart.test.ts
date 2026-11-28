// Tests for the chart gap helper.

import { describe, expect, it } from 'vitest';
import { withGaps } from '../src';

describe('withGaps', () => {
  it('breaks the line on silences longer than 5 minutes', () => {
    const min = 60_000;
    const out = withGaps([{ t: 0, value: 1 }, { t: min, value: 2 }, { t: 30 * min, value: 3 }]);
    expect(out.map((p) => p.value)).toEqual([1, 2, null, 3]);
  });

  it('leaves continuous data untouched', () => {
    const pts = [{ t: 0, value: 1 }, { t: 2000, value: 2 }];
    expect(withGaps(pts)).toEqual(pts);
  });
});
