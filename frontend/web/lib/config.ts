// Public config inlined at build time (NEXT_PUBLIC_* needs direct property access).
// The Go API address is server-only (API_URL).
export const config = {
  googleMapsApiKey: process.env.NEXT_PUBLIC_GOOGLE_MAPS_API_KEY ?? '',
  googleMapsMapId: process.env.NEXT_PUBLIC_GOOGLE_MAPS_MAP_ID ?? 'DEMO_MAP_ID',
};
