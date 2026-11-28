// In-app toasts for new real-time alerts (admins only).
import type { Alert } from '@simon/shared';
import { TriangleAlert, X } from 'lucide-react';
import Link from 'next/link';
import { alertMessage } from '@/lib/alerts/alert-message';

type Props = { toasts: Alert[]; vehicleName: (id: string) => string; onDismiss: (id: string) => void };

export function AlertToasts({ toasts, vehicleName, onDismiss }: Props) {
  return (
    <div className="pointer-events-none fixed right-5 bottom-5 z-50 flex w-96 flex-col gap-3">
      {toasts.map((a) => {
        const critical = a.severity === 'critical';
        const { title, body } = alertMessage(a, vehicleName(a.vehicleId));
        return (
          <div key={a.id} role="alert" className="pointer-events-auto flex items-start gap-3 rounded-2xl bg-ink p-4 text-white shadow-float">
            <span className={`flex size-9 shrink-0 items-center justify-center rounded-xl ${critical ? 'bg-danger' : 'bg-warning'}`}>
              <TriangleAlert className="size-4" />
            </span>
            <div className="min-w-0 flex-1">
              <p className="font-semibold">{title}</p>
              <p className="mt-0.5 text-sm text-[#afc0de]">{body}</p>
              <Link href="/alerts" className="mt-2 inline-block text-sm font-medium text-white underline underline-offset-2">Ver alertas</Link>
            </div>
            <button onClick={() => onDismiss(a.id)} aria-label="Cerrar" className="text-[#afc0de] hover:text-white"><X className="size-4" /></button>
          </div>
        );
      })}
    </div>
  );
}
