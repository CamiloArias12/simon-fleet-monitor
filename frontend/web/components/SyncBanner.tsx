// Banner with the data status: live, cached while offline, and pending actions.
import { timeAgo, useFleetState, useSyncStatus } from '@simon/shared';
import { CloudOff, CloudUpload, RefreshCw, type LucideIcon } from 'lucide-react';
import { useNow } from '@/lib/use-now';

export function SyncBanner() {
  const status = useSyncStatus();
  const { lastSyncedAt } = useFleetState();
  const now = useNow();
  const pending = status.pending > 0 ? ` · ${status.pending} acción(es) pendiente(s) de envío` : '';

  if (!status.online) {
    const age = lastSyncedAt ? `datos de ${timeAgo(lastSyncedAt, now)}` : 'sin datos guardados';
    return <Banner className="bg-warning-soft text-warning" icon={CloudOff}>{`Sin conexión · mostrando ${age}${pending}`}</Banner>;
  }
  if (status.socket === 'closed') {
    return <Banner className="bg-neutral-soft text-muted" icon={RefreshCw}>{`Reconectando en tiempo real…${pending}`}</Banner>;
  }
  if (status.pending > 0) {
    return <Banner className="bg-primary-soft text-primary" icon={CloudUpload}>Enviando acciones pendientes…</Banner>;
  }
  return null;
}

function Banner({ className, icon: Icon, children }: { className: string; icon: LucideIcon; children: string }) {
  return (
    <div role="status" className={`flex items-center justify-center gap-2 px-4 py-2 text-sm font-medium ${className}`}>
      <Icon className="size-4" aria-hidden /> {children}
    </div>
  );
}
