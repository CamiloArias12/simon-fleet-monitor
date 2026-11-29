// Client boundary of the protected area: puts the server data in the offline store and keeps it live.
'use client';

import { FleetProvider, usePendingAlerts, useVehicles, type Alert, type User } from '@simon/shared';
import { useRouter } from 'next/navigation';
import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { AlertToasts } from '@/components/AlertToasts';
import { AppSidebar } from '@/components/AppSidebar';
import { SyncBanner } from '@/components/SyncBanner';
import { alertMessage } from '@/lib/alerts/alert-message';
import { createAlertSound } from '@/lib/alerts/alert-sound';
import { showSystemNotification } from '@/lib/alerts/system-notifications';
import { useFleetBootstrap } from '@/lib/fleet/use-fleet-bootstrap';
import type { FleetSnapshot } from '@/lib/server/fleet';

const TOAST_MS = 8000;

type Props = { user: User; snapshot: FleetSnapshot | null; children: ReactNode };

export function FleetShell({ user, snapshot, children }: Props) {
  const router = useRouter();
  const [toasts, setToasts] = useState<Alert[]>([]);
  const [sound] = useState(createAlertSound);
  const dismiss = useCallback((id: string) => setToasts((t) => t.filter((a) => a.id !== id)), []);

  const { store, sync } = useFleetBootstrap(user, snapshot, onAlert);

  function onAlert(alert: Alert) {
    setToasts((t) => [alert, ...t.filter((a) => a.id !== alert.id)].slice(0, 3));
    setTimeout(() => dismiss(alert.id), TOAST_MS);
    const critical = alert.severity === 'critical';
    sound.play(critical);
    const name = store.getState().vehicles.find((v) => v.id === alert.vehicleId)?.name ?? 'Vehículo';
    showSystemNotification({ ...alertMessage(alert, name), tag: alert.id, urgent: critical, onClick: () => router.push('/alerts') });
  }

  useEffect(() => {
    const unlock = () => sound.unlock();
    window.addEventListener('pointerdown', unlock, { once: true });
    window.addEventListener('keydown', unlock, { once: true });
    return () => {
      window.removeEventListener('pointerdown', unlock);
      window.removeEventListener('keydown', unlock);
    };
  }, [sound]);

  return (
    <FleetProvider store={store} sync={sync} isAdmin={user.role === 'admin'}>
      <Shell user={user} toasts={toasts} onDismiss={dismiss} onEnableNotifications={sound.unlock}>{children}</Shell>
    </FleetProvider>
  );
}

type ShellProps = { user: User; toasts: Alert[]; onDismiss: (id: string) => void; onEnableNotifications: () => void; children: ReactNode };

function Shell({ user, toasts, onDismiss, onEnableNotifications, children }: ShellProps) {
  const pendingAlerts = usePendingAlerts();
  const vehicles = useVehicles();
  const vehicleName = (id: string) => vehicles.find((v) => v.id === id)?.name ?? 'Vehículo';

  return (
    <div className="flex h-dvh">
      <AppSidebar user={user} pendingAlerts={pendingAlerts.length} onEnableNotifications={onEnableNotifications} />
      <div className="flex min-w-0 flex-1 flex-col">
        <SyncBanner />
        <main className="min-h-0 flex-1">{children}</main>
      </div>
      <AlertToasts toasts={toasts} vehicleName={vehicleName} onDismiss={onDismiss} />
    </div>
  );
}
