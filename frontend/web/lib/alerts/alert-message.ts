// Title and body of a new-alert notice (toast and system notification).
import { formatAutonomy, formatLiters, type Alert } from '@simon/shared';

export function alertMessage(alert: Alert, vehicleName: string): { title: string; body: string } {
  const title = `${alert.severity === 'critical' ? 'Combustible crítico' : 'Combustible bajo'} · ${vehicleName}`;
  const body = `Autonomía ${formatAutonomy(alert.autonomyMinutes)} · quedan ${formatLiters(alert.fuelLiters)}`;
  return { title, body };
}
