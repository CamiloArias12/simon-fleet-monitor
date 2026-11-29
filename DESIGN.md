# DESIGN.md — Simon Fleet Monitor

Sistema de monitoreo IoT para flotas vehiculares: los vehículos envían datos de GPS, combustible y temperatura; el backend los guarda, predice cuándo se quedarán sin combustible y avisa en tiempo real a un dashboard web y a una app móvil.

**Contenido**

1. [Arquitectura](#1-arquitectura)
2. [Modelo de datos](#2-modelo-de-datos)
3. [Stack](#3-stack)
4. [Backend](#4-backend)
5. [Estrategia offline](#5-estrategia-offline)
6. [Web y mobile](#6-web-y-mobile)
7. [Trade-offs](#7-trade-offs)
8. [Mejoras futuras](#8-mejoras-futuras)

---

## 1. Arquitectura

![Arquitectura de Simon Fleet Monitor](docs/arquitectura.png)

---

## 2. Modelo de datos

![Modelo entidad-relación](docs/modelo-er.png)

---

## 3. Stack

| Parte | Tecnologías |
|---|---|
| Backend | Go, Fiber, GORM, PostgreSQL, Redis, RabbitMQ |
| Web | Next.js, TypeScript, Google Maps, Recharts, Tailwind CSS, IndexedDB |
| Mobile | Expo (React Native), TypeScript, react-native-maps, Firebase Cloud Messaging, SQLite, expo-secure-store |
| Infraestructura | Docker Compose |

---

## 4. Backend

### Capas

```
backend/
├── cmd/api          punto de entrada
├── cmd/db           migraciones y seeders
├── cmd/worker       workers de telemetría y notificaciones
├── cmd/simulator    simulador de vehículos
├── config/          variables de entorno
├── initialize/      arranque: DB, Redis, dependencias, rutas
├── database/        modelos y migraciones
├── pkg/dto          contratos de entrada y salida
├── pkg/handler      HTTP
├── pkg/service      casos de uso y lógica de negocio
├── pkg/repository   PostgreSQL: un repositorio por entidad
├── pkg/cache        Redis: estado en vivo, ventana de combustible, caché de claves, rate limit
├── pkg/realtime     eventos en tiempo real (Redis Pub/Sub) y hub de WebSocket
├── pkg/queue        publicador y consumidor de RabbitMQ
├── pkg/security     JWT, bcrypt, claves de equipo, máscaras
└── tests/           tests por capa
```

| Capa | Hace |
|---|---|
| **Handler** | Parsea, valida, llama al service, responde |
| **Service** | Lógica de negocio: predicción de combustible, alertas, permisos por rol |
| **Repository** | Acceso a las entidades en PostgreSQL |
| **Cache · realtime · queue** | Redis (caché y estado en vivo), Pub/Sub y RabbitMQ, detrás de interfaces del service |

### Endpoints

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| POST | `/auth/login` | Público | Email + contraseña → JWT |
| GET | `/auth/me` | JWT | Usuario actual |
| POST | `/telemetry` | Clave del dispositivo | Lote de lecturas. Responde `202`: aceptado y publicado en RabbitMQ |
| GET | `/vehicles` | JWT | Flota con último estado |
| GET | `/vehicles/:id` | JWT | Detalle de un vehículo |
| GET | `/vehicles/:id/history?sensors=gps,fuel&from=&to=` | JWT | Historial para gráficos y recorrido |
| GET | `/alerts?status=` | Admin | Alertas |
| POST | `/alerts/:id/ack` | Admin | Reconocer una alerta |
| POST | `/push-tokens` | JWT | Registrar el token FCM del celular |
| DELETE | `/push-tokens/:token` | JWT | Quitarlo al cerrar sesión |
| GET | `/ws?token=` | JWT | Eventos en tiempo real |

---

## 5. Estrategia offline

La conexión se puede perder en dos lugares:

| Quién pierde la conexión | Problema | Solución |
|---|---|---|
| **Navegador (web)** | El navegador pierde la red o la API está caída | Datos en **IndexedDB** y páginas visitadas en el service worker: sin conexión se ve la última posición de cada vehículo. "Reconocer" queda en cola y se envía al volver la conexión. |
| **Celular (app)** | El celular pierde cobertura o la API está caída | Caché en **SQLite** (expo-sqlite). Las acciones (reconocer una alerta) quedan en una cola guardada y se envían solas al volver la conexión. |

---

## 6. Web y mobile

Las dos aplicaciones comparten (`frontend/shared`) los contratos con la API, el store, el outbox y el motor de sync. Cada una le dice al motor cómo cargar datos, cómo enviar acciones y de dónde llega el tiempo real.

| Pantalla | Contenido |
|---|---|
| **Login** | Email y contraseña. |
| **Mapa** | Un marcador por vehículo que se mueve en vivo, rota según el rumbo y cambia de color según el combustible. Lista con serial, velocidad, combustible y "visto hace X s". |
| **Detalle del vehículo** | Gráficos de velocidad y combustible por rango (1 h, 6 h, 24 h). Admin ve consumo y autonomía. |
| **Alertas** (solo admin) | Abiertas primero, con severidad, autonomía y botón "Reconocer". No existe para el viewer. |

| | Web | Mobile |
|---|---|---|
| Rutas | `app/login`, `app/(fleet)/…` | `app/login`, `app/(tabs)/…` |
| Habla con | Solo el servidor de Next | La API Go |
| Sesión | Cookie `httpOnly` (la lee solo el servidor) | expo-secure-store (cifrado) |
| Protección de rutas | `proxy.ts`, antes de renderizar (sin sesión → `/login`; viewer en `/alerts` → `/`) | Al iniciar la app |
| Datos iniciales | Server Components (`app/(fleet)/layout.tsx`, detalle con `?range=`) | REST |
| Acciones | Server Actions (login, logout, reconocer) | REST |
| Tiempo real | SSE (`/api/events`): el servidor de Next abre el WebSocket a Go y reenvía los eventos | WebSocket |
| Caché | IndexedDB + service worker | SQLite (expo-sqlite) |
| Alertas con la app cerrada | — | Push FCM |

---

## 7. Trade-offs

| Decisión | Beneficio | Coste |
|---|---|---|
| Monorepo Go + pnpm | Todo en un repo, versionado junto | Dos lenguajes con herramientas distintas |
| Ingesta con cola (RabbitMQ + worker) | Aguanta picos; la base recibe lotes | Más procesos que levantar y monitorear (RabbitMQ y el worker) |
| PostgreSQL estándar | Integridad (`UNIQUE`, `CHECK`) y entorno reproducible | Sin optimización time-series |
| Redis para estado en vivo y eventos | Lecturas rápidas y varias copias de la API | Pub/Sub sin garantía de entrega |
| Next.js como BFF | El JWT nunca llega al navegador | Un salto más y un WebSocket por pestaña |
| Expo + Firebase | Un código para Android e iOS, con push | Requiere development build y configuración |
| Google Maps | Mapa completo en web y mobile | Facturación, API keys y sin mapa offline |

---

## 8. Mejoras futuras

| Mejora | Para qué |
|---|---|
| Refresh token | Sesiones largas sin un JWT que dure 12 h |
| Migraciones versionadas | Cambios de esquema controlados, en vez de `AutoMigrate` |
| Empresas (multi-tenant) | Que cada cliente vea solo su flota; hoy todos los usuarios ven todos los vehículos |
| Métricas y logs centralizados | Ver el tamaño de la cola, la latencia y los errores en un panel (Prometheus + Grafana) |
| Documentación de la API (OpenAPI) | Que otro equipo integre sin leer el código |
