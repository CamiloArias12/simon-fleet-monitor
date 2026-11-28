// Vehicle detail. The range lives in the URL (?range=6h): changing it re-renders on the server.
import type { Metadata } from 'next';
import { Suspense } from 'react';
import { VehicleDetail } from '@/components/vehicle/VehicleDetail';
import { parseRange } from '@/lib/fleet/ranges';
import { loadHistory } from '@/lib/server/fleet';

export const metadata: Metadata = { title: 'Vehículo · Simon Fleet Monitor' };

type Props = {
  params: Promise<{ id: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export default function VehiclePage({ params, searchParams }: Props) {
  return (
    <div className="h-full overflow-y-auto">
      <Suspense fallback={<p className="p-6 text-muted">Cargando historial…</p>}>
        <VehicleData params={params} searchParams={searchParams} />
      </Suspense>
    </div>
  );
}

async function VehicleData({ params, searchParams }: Props) {
  const { id } = await params;
  const range = parseRange((await searchParams).range);
  const history = await loadHistory(id, range);
  return <VehicleDetail id={id} range={range} history={history} />;
}
