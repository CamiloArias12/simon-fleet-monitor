// App navigation: brand, sections and the account; collapses to an icon rail on small screens.
import type { User } from '@simon/shared';
import { Bell, Map as MapIcon, type LucideIcon } from 'lucide-react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { logoutAction } from '@/app/(fleet)/actions';
import { BrandMark } from '@/components/ui/BrandMark';
import { NotificationToggle } from '@/components/NotificationToggle';
import { UserMenu } from '@/components/UserMenu';
import { createIndexedDbStorage } from '@/lib/platform/indexeddb';
import { wipeOfflineData } from '@/lib/fleet/offline-data';

type Props = { user: User; pendingAlerts: number; onEnableNotifications: () => void };

async function logout() {
  await wipeOfflineData(createIndexedDbStorage());
  await logoutAction();
}

export function AppSidebar({ user, pendingAlerts, onEnableNotifications }: Props) {
  const pathname = usePathname();
  const isAdmin = user.role === 'admin';

  return (
    <aside className="flex w-[72px] shrink-0 flex-col border-r border-line bg-surface lg:w-60">
      <Link href="/" className="flex h-16 items-center gap-2.5 px-5 lg:px-5">
        <BrandMark className="size-8 shrink-0" />
        <span className="hidden font-semibold tracking-tight lg:inline">Simon Fleet</span>
      </Link>

      <nav className="flex flex-1 flex-col gap-1 px-3 pt-2" aria-label="Secciones">
        <p className="hidden px-3 pb-1 text-[11px] font-semibold tracking-wider text-subtle uppercase lg:block">Monitoreo</p>
        <NavItem href="/" label="Mapa" icon={MapIcon} active={pathname === '/' || pathname.startsWith('/vehicles')} />
        {isAdmin && <NavItem href="/alerts" label="Alertas" icon={Bell} active={pathname === '/alerts'} badge={pendingAlerts} />}
      </nav>

      {isAdmin && (
        <div className="px-3 pb-3">
          <NotificationToggle onEnable={onEnableNotifications} />
        </div>
      )}

      <div className="border-t border-line p-3">
        <UserMenu user={user} logout={logout} />
      </div>
    </aside>
  );
}

function NavItem({ href, label, icon: Icon, active, badge }: { href: string; label: string; icon: LucideIcon; active: boolean; badge?: number }) {
  return (
    <Link href={href} aria-current={active ? 'page' : undefined} title={label}
      className={`relative flex items-center justify-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition lg:justify-start ${active ? 'bg-primary-soft text-primary' : 'text-muted hover:bg-neutral-soft hover:text-ink'}`}>
      <Icon className="size-5 shrink-0" aria-hidden />
      <span className="hidden lg:inline">{label}</span>
      {badge ? (
        <span className="absolute top-1 right-1 rounded-full bg-danger px-1.5 py-0.5 text-[11px] leading-none font-semibold text-white lg:static lg:ml-auto">
          {badge}
        </span>
      ) : null}
    </Link>
  );
}
