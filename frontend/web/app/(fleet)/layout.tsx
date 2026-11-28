// Protected layout: loads the fleet on the server and hands it to FleetShell; router.refresh() re-runs it.
import { redirect } from 'next/navigation';
import { Suspense, type ReactNode } from 'react';
import { FleetShell } from '@/components/fleet/FleetShell';
import { FullScreenMessage } from '@/components/FullScreenMessage';
import { loadFleetSnapshot } from '@/lib/server/fleet';
import { readSession } from '@/lib/server/session';

export default function FleetLayout({ children }: { children: ReactNode }) {
  return (
    <Suspense fallback={<FullScreenMessage text="Cargando flota…" />}>
      <FleetData>{children}</FleetData>
    </Suspense>
  );
}

async function FleetData({ children }: { children: ReactNode }) {
  const session = await readSession();
  if (!session) redirect('/login');
  const snapshot = await loadFleetSnapshot(session);
  return <FleetShell user={session.user} snapshot={snapshot}>{children}</FleetShell>;
}
