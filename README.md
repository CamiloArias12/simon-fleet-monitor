# Simon Fleet Monitor

IoT monitoring system for vehicle fleets: telemetry ingestion, predictive fuel alerts, live dashboard and mobile app.

| Folder     | Stack                                              |
|------------|----------------------------------------------------|
| `backend/` | Go · Fiber · GORM · PostgreSQL · Redis · WebSockets |
| `web/`     | Next.js · TypeScript · Google Maps · Recharts · IndexedDB |
| `mobile/`  | React Native · Expo · TypeScript · Google Maps · Firebase Cloud Messaging |

- **[DESIGN.md](DESIGN.md)** — stack choices, architecture, data model, predictive alerts, offline strategy and trade-offs.
- **[SETUP.md](SETUP.md)** — local deployment guide for API, web and mobile.
