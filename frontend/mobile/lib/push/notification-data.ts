// Reads the vehicle id from an alert notification (payload from pkg/service/notification_content.go).
type NotificationLike = { data?: Record<string, unknown> } | null | undefined;

export function vehicleIdOf(message: NotificationLike): string | null {
  const data = message?.data;
  return data?.type === 'alert' && typeof data.vehicleId === 'string' && data.vehicleId !== '' ? data.vehicleId : null;
}
