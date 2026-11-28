// Map and list sharing the selected vehicle and live data.
'use client';

import { useSyncStatus, useVehicles } from '@simon/shared';
import { useState } from 'react';
import { FleetMap } from './FleetMap';
import { VehicleList } from './VehicleList';

export function FleetView() {
  const vehicles = useVehicles();
  const { online } = useSyncStatus();
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const select = (id: string) => setSelectedId((cur) => (cur === id ? null : id));

  return (
    <div className="flex h-full flex-col md:flex-row">
      <section className="h-1/2 min-h-0 flex-1 md:h-full">
        <FleetMap vehicles={vehicles} selectedId={selectedId} onSelect={select} online={online} />
      </section>
      <aside className="h-1/2 overflow-y-auto border-t border-line bg-bg md:h-full md:w-[440px] md:border-t-0 md:border-l">
        <VehicleList vehicles={vehicles} selectedId={selectedId} onSelect={select} />
      </aside>
    </div>
  );
}
