// Clears a token the API rejected and goes to the login (cookies cannot change while rendering).
import { NextResponse } from 'next/server';
import { SESSION_COOKIE } from '@/lib/server/session-cookie';

export function GET(request: Request) {
  const response = NextResponse.redirect(new URL('/login', request.url));
  response.cookies.delete(SESSION_COOKIE);
  return response;
}
