// Root layout: fonts, metadata and the service worker registration.
import type { Metadata, Viewport } from 'next';
import { Inter, JetBrains_Mono } from 'next/font/google';
import type { ReactNode } from 'react';
import { ServiceWorker } from '@/components/ServiceWorker';
import './globals.css';

const sans = Inter({ variable: '--font-inter', subsets: ['latin'] });
const mono = JetBrains_Mono({ variable: '--font-mono-family', subsets: ['latin'] });

export const metadata: Metadata = {
  title: 'Simon Fleet Monitor',
  description: 'Monitoreo de flota en tiempo real',
};

export const viewport: Viewport = { themeColor: '#1d4ed8' };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="es" className={`${sans.variable} ${mono.variable}`}>
      <body className="bg-bg text-ink antialiased">
        {children}
        <ServiceWorker />
      </body>
    </html>
  );
}
