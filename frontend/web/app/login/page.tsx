// Login page: a static server frame around the client LoginForm.
import type { Metadata } from 'next';
import { LoginForm } from '@/components/auth/LoginForm';
import { BrandMark } from '@/components/ui/BrandMark';

export const metadata: Metadata = { title: 'Ingresar · Simon Fleet Monitor' };

const features = [
  'Ubicación de cada vehículo en tiempo real',
  'Predicción de combustible y alertas antes de quedarse sin él',
  'Funciona sin conexión con los últimos datos',
];

export default function LoginPage() {
  return (
    <main className="grid min-h-dvh lg:grid-cols-[1.1fr_1fr]">
      <section className="relative hidden overflow-hidden bg-gradient-to-br from-[#0b1220] via-[#14244a] to-[#1e3a8a] p-12 text-white lg:flex lg:flex-col lg:justify-between">
        <div aria-hidden className="absolute -right-32 -bottom-32 size-[560px] rounded-full border-[40px] border-white/5" />
        <div aria-hidden className="absolute -right-10 -bottom-10 size-[320px] rounded-full border-[28px] border-white/5" />
        <div className="flex items-center gap-3">
          <BrandMark className="size-10" />
          <span className="text-lg font-semibold">Simon Fleet</span>
        </div>
        <div className="relative max-w-md space-y-6">
          <h1 className="text-4xl leading-tight font-bold tracking-tight">Tu flota, en vivo y bajo control.</h1>
          <ul className="space-y-3 text-[#afc0de]">
            {features.map((f) => (
              <li key={f} className="flex items-start gap-3">
                <span className="mt-1.5 size-2 shrink-0 rounded-full bg-primary" />
                {f}
              </li>
            ))}
          </ul>
        </div>
        <p className="relative text-sm text-[#7d8fb3]">Simon Movilidad · Monitoreo IoT de flotas</p>
      </section>

      <section className="flex items-center justify-center p-6 sm:p-12">
        <div className="w-full max-w-sm space-y-8">
          <div className="flex items-center gap-3 lg:hidden">
            <BrandMark className="size-10" />
            <span className="text-lg font-semibold">Simon Fleet</span>
          </div>
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight">Iniciar sesión</h2>
            <p className="text-sm text-muted">Ingresa con tu cuenta para ver la flota.</p>
          </div>
          <LoginForm />
        </div>
      </section>
    </main>
  );
}
