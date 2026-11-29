# Simon Fleet Monitor

IoT monitoring system for vehicle fleets: telemetry ingestion, predictive fuel alerts, live dashboard and mobile app.

| Folder             | Stack                                                                     |
|--------------------|---------------------------------------------------------------------------|
| `backend/`         | Go · Fiber · GORM · PostgreSQL · Redis · RabbitMQ · WebSockets            |
| `frontend/web/`    | Next.js · TypeScript · Google Maps · Recharts · IndexedDB                 |
| `frontend/mobile/` | React Native · Expo · TypeScript · Google Maps · SQLite · Firebase Cloud Messaging |
| `frontend/shared/` | TypeScript logic shared by web and mobile (API client, store, offline sync) |

- **[DESIGN.md](DESIGN.md)** — stack choices, architecture, data model, predictive alerts, offline strategy and trade-offs.
- **[SETUP.md](SETUP.md)** — local deployment guide for API, web and mobile.
