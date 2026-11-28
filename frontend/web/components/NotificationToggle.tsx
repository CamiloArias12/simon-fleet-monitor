// Alert notifications control. The permission prompt needs a click (browsers block it
// otherwise), and that click also unlocks the alert sound.
import { BellOff, BellRing, Volume2 } from 'lucide-react';
import { useState, useSyncExternalStore } from 'react';
import {
  notificationPermission,
  requestNotificationPermission,
  subscribeToNotificationPermission,
  type NotificationPermissionState,
} from '@/lib/alerts/system-notifications';

type Props = { onEnable: () => void };

export function NotificationToggle({ onEnable }: Props) {
  const live = useSyncExternalStore(subscribeToNotificationPermission, notificationPermission, () => 'default' as const);
  const [answer, setAnswer] = useState<NotificationPermissionState | null>(null);
  const permission = answer ?? live;

  if (permission === 'unsupported') return null;

  if (permission === 'granted') {
    return (
      <Row icon={<BellRing className="size-5 text-success" />} title="Avisos activos" detail="Notificación y sonido" />
    );
  }
  if (permission === 'denied') {
    return (
      <Row icon={<BellOff className="size-5 text-subtle" />} title="Avisos bloqueados" detail="Permítelos en el candado de la barra de direcciones" />
    );
  }
  return (
    <button onClick={async () => { onEnable(); setAnswer(await requestNotificationPermission()); }} title="Activar avisos de alertas"
      className="flex w-full items-center justify-center gap-3 rounded-xl bg-primary-soft px-3 py-2.5 text-left text-sm font-medium text-primary transition hover:bg-primary hover:text-white lg:justify-start">
      <Volume2 className="size-5 shrink-0" aria-hidden />
      <span className="hidden lg:inline">Activar avisos</span>
    </button>
  );
}

function Row({ icon, title, detail }: { icon: React.ReactNode; title: string; detail: string }) {
  return (
    <div className="flex items-center justify-center gap-3 px-3 py-2 lg:justify-start" title={`${title}: ${detail}`}>
      <span className="shrink-0">{icon}</span>
      <span className="hidden min-w-0 lg:block">
        <span className="block text-sm font-medium">{title}</span>
        <span className="block text-xs leading-snug text-subtle">{detail}</span>
      </span>
    </div>
  );
}
