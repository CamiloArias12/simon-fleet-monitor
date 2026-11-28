// Fleet page: map and vehicle list.
import type { Metadata } from 'next';
import { FleetView } from '@/components/fleet/FleetView';

export const metadata: Metadata = { title: 'Mapa · Simon Fleet Monitor' };

export default function FleetPage() {
  return <FleetView />;
}
