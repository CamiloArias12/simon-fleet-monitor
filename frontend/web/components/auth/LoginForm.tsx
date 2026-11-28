// Login form on useActionState; defaultValue keeps the email after a failed attempt.
'use client';

import { ArrowRight, CircleAlert, Eye, EyeOff, Lock, Mail } from 'lucide-react';
import { useActionState, useState, type ReactNode } from 'react';
import { loginAction, type LoginFormState } from '@/app/login/actions';

const initialState: LoginFormState = { email: '', error: null };

export function LoginForm() {
  const [state, formAction, isPending] = useActionState(loginAction, initialState);
  const [showPassword, setShowPassword] = useState(false);

  return (
    <form action={formAction} className="space-y-5">
      <Field id="email" label="Email" icon={<Mail className="size-4" />}>
        <input id="email" name="email" type="email" required autoComplete="email" defaultValue={state.email} placeholder="tu@empresa.co"
          className="w-full bg-transparent py-2.5 outline-none placeholder:text-subtle" />
      </Field>

      <Field id="password" label="Contraseña" icon={<Lock className="size-4" />}>
        <input id="password" name="password" type={showPassword ? 'text' : 'password'} required autoComplete="current-password" placeholder="••••••••"
          className="w-full bg-transparent py-2.5 outline-none placeholder:text-subtle" />
        <button type="button" onClick={() => setShowPassword((v) => !v)} className="text-subtle hover:text-muted"
          aria-label={showPassword ? 'Ocultar contraseña' : 'Mostrar contraseña'}>
          {showPassword ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
        </button>
      </Field>

      {state.error && (
        <p role="alert" className="flex items-center gap-2 rounded-xl bg-danger-soft px-3 py-2.5 text-sm font-medium text-danger">
          <CircleAlert className="size-4 shrink-0" /> {state.error}
        </p>
      )}

      <button type="submit" disabled={isPending}
        className="flex w-full items-center justify-center gap-2 rounded-xl bg-primary py-3 text-sm font-semibold text-white shadow-card transition hover:bg-primary-strong disabled:opacity-60">
        {isPending ? 'Ingresando…' : <>Ingresar <ArrowRight className="size-4" /></>}
      </button>
    </form>
  );
}

function Field({ id, label, icon, children }: { id: string; label: string; icon: ReactNode; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <label htmlFor={id} className="block text-sm font-medium text-muted">{label}</label>
      <div className="flex items-center gap-2.5 rounded-xl border border-line bg-surface-muted px-3 text-subtle transition focus-within:border-primary focus-within:bg-surface focus-within:ring-4 focus-within:ring-primary-soft">
        {icon}
        <div className="contents text-ink">{children}</div>
      </div>
    </div>
  );
}
