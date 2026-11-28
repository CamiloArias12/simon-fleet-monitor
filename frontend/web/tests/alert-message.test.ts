// Tests for the new-alert notice text.
import type { Alert } from '@simon/shared';
import { describe, expect, it } from 'vitest';
import { alertMessage } from '../lib/alerts/alert-message';

const alert = (over: Partial<Alert>): Alert => ({
  id: 'a1', vehicleId: 'v1', type: 'low_fuel', severity: 'warning', status: 'open', message: '',
  autonomyMinutes: 60, consumptionLph: 10.7, fuelLiters: 10.64, createdAt: '2026-11-28T12:00:00Z', ...over,
});

describe('alertMessage', () => {
  it('names the severity and the vehicle, with autonomy and fuel left', () => {
    expect(alertMessage(alert({}), 'Camión 02')).toEqual({
      title: 'Combustible bajo · Camión 02',
      body: 'Autonomía 1 h · quedan 10.6 L',
    });
    expect(alertMessage(alert({ severity: 'critical', autonomyMinutes: 25 }), 'Furgón 04').title).toBe('Combustible crítico · Furgón 04');
  });
});
