// Acknowledges alerts through the Server Action, mapping failures to outbox errors:
// NetworkError (retry later) or ApiError (4xx is dropped).
import { apiError, networkError, type Alert } from '@simon/shared';
import { acknowledgeAlertAction } from '@/app/(fleet)/actions';

export async function acknowledgeAlertViaServer(alertId: string): Promise<Alert> {
  let result: Awaited<ReturnType<typeof acknowledgeAlertAction>>;
  try {
    result = await acknowledgeAlertAction(alertId);
  } catch (err) {
    throw networkError(err);
  }
  if (!result.ok) throw apiError(result.status, `acknowledge failed: HTTP ${result.status}`);
  return result.alert;
}
