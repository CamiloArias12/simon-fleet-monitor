// Account menu; it doubles as the logout confirmation, so a stray click never ends the session.
import { initialsOf, type User } from '@simon/shared';
import { ChevronsUpDown, Eye, LogOut, ShieldCheck } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Chip } from '@/components/ui/Chip';

type Props = { user: User; logout: () => Promise<void> };

export function UserMenu({ user, logout }: Props) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const isAdmin = user.role === 'admin';

  useEffect(() => {
    if (!open) return;
    const onClick = (e: MouseEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', onClick);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onClick);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={root} className="relative">
      {open && (
        <div role="menu" className="absolute bottom-full left-0 z-50 mb-2 w-72 rounded-2xl border border-line bg-surface p-2 shadow-float">
          <div className="flex items-center gap-3 p-3">
            <Avatar user={user} size="size-12" text="text-base" />
            <div className="min-w-0">
              <p className="truncate font-semibold">{user.name}</p>
              <p className="truncate text-sm text-muted">{user.email}</p>
            </div>
          </div>
          <div className="px-3 pb-3">
            <Chip label={isAdmin ? 'Administrador' : 'Solo lectura'} tone={isAdmin ? 'primary' : 'neutral'} icon={isAdmin ? ShieldCheck : Eye} />
          </div>
          <div className="border-t border-divider pt-2">
            <form action={logout}>
              <button type="submit" role="menuitem"
                className="flex w-full items-center gap-2.5 rounded-xl px-3 py-2.5 text-sm font-semibold text-danger transition hover:bg-danger-soft">
                <LogOut className="size-4" /> Cerrar sesión
              </button>
            </form>
          </div>
        </div>
      )}

      <button onClick={() => setOpen((v) => !v)} aria-haspopup="menu" aria-expanded={open} aria-label={`Cuenta de ${user.name}`}
        className={`flex w-full items-center justify-center gap-3 rounded-xl p-2 text-left transition lg:justify-start ${open ? 'bg-neutral-soft' : 'hover:bg-neutral-soft'}`}>
        <Avatar user={user} size="size-9" text="text-sm" />
        <span className="hidden min-w-0 flex-1 lg:block">
          <span className="block truncate text-sm font-medium">{user.name}</span>
          <span className="block truncate text-xs text-subtle">{isAdmin ? 'Administrador' : 'Solo lectura'}</span>
        </span>
        <ChevronsUpDown className="hidden size-4 text-subtle lg:block" aria-hidden />
      </button>
    </div>
  );
}

function Avatar({ user, size, text }: { user: User; size: string; text: string }) {
  const isAdmin = user.role === 'admin';
  return (
    <span className="relative inline-flex shrink-0">
      <span className={`flex ${size} items-center justify-center rounded-full font-semibold text-white ${text} ${isAdmin ? 'bg-primary' : 'bg-muted'}`}>
        {initialsOf(user.name)}
      </span>
      {isAdmin && (
        <span className="absolute -right-1 -bottom-1 flex size-4.5 items-center justify-center rounded-full bg-surface">
          <ShieldCheck className="size-3 text-primary" aria-hidden />
        </span>
      )}
    </span>
  );
}
