// Tests for reading the vehicle id from notifications.

import { describe, expect, it } from 'vitest';
import { vehicleIdOf } from '../lib/push/notification-data';

describe('vehicleIdOf', () => {
  it('reads the vehicle of an alert notification', () => {
    expect(vehicleIdOf({ data: { type: 'alert', alertId: 'a1', vehicleId: 'v1' } })).toBe('v1');
  });

  it('ignores other notifications and missing data', () => {
    expect(vehicleIdOf({ data: { type: 'news', vehicleId: 'v1' } })).toBeNull();
    expect(vehicleIdOf({ data: { type: 'alert' } })).toBeNull();
    expect(vehicleIdOf({})).toBeNull();
    expect(vehicleIdOf(null)).toBeNull();
  });
});
