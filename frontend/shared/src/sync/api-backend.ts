// Sync backend on the REST client, for mobile; the web gets these pieces from Next.js.

import type { ApiClient } from '../api/client';
import type { FleetStore } from '../store/store';
import type { FleetSyncOptions } from '../types/options';

export function createApiBackend(
  api: ApiClient,
  store: FleetStore,
  isAdmin: boolean,
): Pick<FleetSyncOptions, 'refresh' | 'acknowledgeAlert' | 'loadHistory'> {
  return {
    async refresh() {
      const at = new Date().toISOString();
      const [vehicles, alerts] = await Promise.all([api.vehicles(), isAdmin ? api.alerts('all', 200) : null]);
      store.dispatch({ type: 'snapshot/loaded', vehicles, alerts, at });
    },
    acknowledgeAlert: (alertId) => api.acknowledgeAlert(alertId),
    loadHistory: (vehicleId, q) => api.history(vehicleId, q),
  };
}
