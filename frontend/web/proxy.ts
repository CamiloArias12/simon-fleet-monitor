// Route protection before rendering. The matcher skips API routes (they answer 401), the
// service worker, the manifest and static files (icons must load on the login page).
import { isExpired } from '@simon/shared/api';
import { NextResponse, type NextRequest } from 'next/server';
import { parseSession, SESSION_COOKIE } from '@/lib/server/session-cookie';

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const session = parseSession(request.cookies.get(SESSION_COOKIE)?.value);
  const valid = session !== null && !isExpired(session);

  if (pathname === '/login') {
    return valid ? NextResponse.redirect(new URL('/', request.url)) : NextResponse.next();
  }
  if (!valid) {
    const response = NextResponse.redirect(new URL('/login', request.url));
    response.cookies.delete(SESSION_COOKIE);
    return response;
  }
  if (pathname.startsWith('/alerts') && session.user.role !== 'admin') {
    return NextResponse.redirect(new URL('/', request.url));
  }
  return NextResponse.next();
}

export const config = {
  matcher: ['/((?!api/|session-expired|_next/|icons/|sw\\.js|manifest\\.webmanifest|.*\\.(?:svg|png|ico)$).*)'],
};
