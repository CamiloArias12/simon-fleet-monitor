// Alerts page (admin-only; proxy.ts redirects viewers).
import type { Metadata } from 'next';
import { AlertsPanel } from '@/components/alerts/AlertsPanel';

export const metadata: Metadata = { title: 'Alertas · Simon Fleet Monitor' };

export default function AlertsPage() {
  return <AlertsPanel />;
}
