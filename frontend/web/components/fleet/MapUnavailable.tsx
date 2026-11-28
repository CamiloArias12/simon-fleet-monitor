// Notice shown instead of the map when Google Maps cannot load.
import { MapPinOff } from 'lucide-react';

export function MapUnavailable({ reason }: { reason: string }) {
  return (
    <div className="flex h-full items-center justify-center bg-bg p-8">
      <div className="max-w-sm space-y-3 rounded-2xl bg-surface p-8 text-center shadow-card">
        <span className="mx-auto flex size-11 items-center justify-center rounded-xl bg-neutral-soft text-muted"><MapPinOff className="size-5" /></span>
        <p className="font-semibold">Mapa no disponible</p>
        <p className="text-sm text-muted">{reason}</p>
      </div>
    </div>
  );
}
