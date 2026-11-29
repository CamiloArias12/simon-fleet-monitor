# SETUP.md — Guía de despliegue local

Guía para levantar las tres partes del sistema en tu máquina: **API**, **web** y **mobile**.

## Puertos

| Servicio | URL |
|---|---|
| API | http://localhost:8080 |
| WebSocket | ws://localhost:8080/ws |
| Web | http://localhost:3000 |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |
| RabbitMQ | localhost:5672 |
| Panel de RabbitMQ | http://localhost:15672 |
| Expo (Metro) | http://localhost:8081 |

## Usuarios de prueba

Los crea el seeder (`./run.sh migrate`):

| Rol | Email | Contraseña | Qué ve |
|---|---|---|---|
| Admin | `admin@simon.co` | `Admin123!` | Todo: seriales completos, alertas, consumo y autonomía |
| Viewer | `viewer@simon.co` | `Viewer123!` | Flota y gráficos con seriales enmascarados (`DEV-****-XC54`), sin alertas |

---

## 1. Requisitos

| Herramienta | Para qué |
|---|---|
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) | Backend, web, simulador y tests |
| [Node.js](https://nodejs.org/) y [pnpm](https://pnpm.io/installation) | App móvil y tests E2E |
| [Go](https://go.dev/dl/) | Solo los tests de integración del backend |
| Android Studio (Android) o Xcode (iOS) | App móvil |
| Proyecto de Google Cloud / Firebase con facturación | Google Maps y notificaciones push (4.1) |
| Cuenta de Apple Developer | Notificaciones push en iOS |

---

## 2. API

### 2.1 Configurar

```bash
git clone https://github.com/CamiloArias12/simon-fleet-monitor.git
cd simon-fleet-monitor/backend
cp .env.example .env
```

El `.env.example` ya funciona para desarrollo local, sin cambiar nada.

**Variables de `backend/.env`:**

| Variable | Ejemplo | Descripción |
|---|---|---|
| `APP_ENV` | `dev` | Entorno |
| `APP_PORT` | `3000` | Puerto de la API dentro del contenedor |
| `API_HOST_PORT` | `8080` | Puerto publicado en tu máquina |
| `CORS_ORIGINS` | `*` | Orígenes permitidos (en producción, el dominio de la web) |
| `LOGS_FILENAME` | *(vacío)* | Si se define, también escribe logs en `/var/log/app/<archivo>` |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` | `simon_admin` / `simon_local_dev` / `simon_fleet` | Credenciales de Postgres. Las usan Postgres y la API. |
| `DB_HOST` | `localhost` | Host de Postgres. Docker Compose lo reemplaza por `postgres`. |
| `DB_PORT` | `5432` | Puerto de Postgres |
| `DB_SSL_MODE` | `disable` | `require` en producción |
| `REDIS_HOST` | `localhost` | Host de Redis. Docker Compose lo reemplaza por `redis`. |
| `REDIS_PORT` | `6379` | Puerto de Redis |
| `REDIS_PASSWORD` | `simon_local_dev` | Contraseña de Redis. La usan Redis y la API. |
| `REDIS_DB` | `0` | Número de base de Redis |
| `REDIS_POOL_SIZE` | `20` | Conexiones máximas al pool de Redis |
| `RABBITMQ_HOST` | `localhost` | Host de RabbitMQ. Docker Compose lo reemplaza por `rabbitmq`. |
| `RABBITMQ_PORT` | `5672` | Puerto AMQP |
| `RABBITMQ_MANAGEMENT_PORT` | `15672` | Puerto del panel web |
| `RABBITMQ_USER` / `RABBITMQ_PASSWORD` | `simon` / `simon_local_dev` | Usuario del broker y del panel web. Los usan RabbitMQ y la API. |
| `JWT_SECRET_KEY` | *(trae una de desarrollo)* | Clave para firmar los JWT, de 32+ bytes. En producción, una propia: `openssl rand -hex 32` |
| `JWT_ISSUER` | `simon-fleet-api` | Emisor del token |
| `JWT_TTL` | `12h` | Duración del token |
| `FCM_ENABLED` | `false` | `true` para enviar notificaciones push con Firebase |
| `FIREBASE_CREDENTIALS_FILE` | `./firebase-service-account.json` | Ruta al JSON de la cuenta de servicio de Firebase (ver 4.1). Es un secreto. |

### 2.2 Levantar

```bash
./run.sh dev       # Postgres + Redis + RabbitMQ + API + worker + simulador, con recarga al guardar
./run.sh migrate   # crea las tablas, los usuarios, los vehículos y sus API keys, y arranca el simulador
```

Comprobar que responde:
```bash
curl localhost:8080/health
# {"database":"up","rabbitmq":"up","redis":"up","status":"ok"}
```

### 2.3 Simulador de vehículos

Lo levanta `./run.sh dev` y empieza a enviar datos cuando `./run.sh migrate` crea las claves de los vehículos (`device-keys.json`). Simula 5 vehículos por calles de Bogotá; a los pocos minutos aparecen alertas de combustible. Para ver lo que envía: `docker logs -f simon-fleet-simulator-dev`.

### 2.4 Tests

```bash
./run.sh test   # go vet + go test -race, dentro del contenedor de la API
```

Los de integración (repositorios contra un PostgreSQL real con testcontainers) corren con Go en tu máquina: `go test -tags integration ./tests/integration/...`.

### 2.5 Comandos de `run.sh`

| Comando | Qué hace |
|---|---|
| `./run.sh dev` | Levanta Postgres, Redis, RabbitMQ, la API, el worker y el simulador, con hot-reload |
| `./run.sh test` | `go vet` y `go test -race` dentro del contenedor de la API |
| `./run.sh migrate` | Ejecuta migraciones y seeders, genera `device-keys.json` y reinicia el simulador con las claves nuevas |
| `./run.sh logs` | Muestra los logs |
| `./run.sh restart` | Reinicia los contenedores (sin releer `.env`: para eso, `./run.sh dev`) |
| `./run.sh attach` | Abre una shell en el contenedor de la API |
| `./run.sh stop` | Apaga los contenedores (conserva los datos) |
| `./run.sh reset` | Apaga y **borra los datos** de Postgres, Redis y RabbitMQ |

---

## 3. Web

### 3.1 Configurar y levantar

La web corre en Docker. Su configuración (`.env`, `compose.*.yml`, `run.sh`) vive en `frontend/web/`; la raíz de `frontend/` es solo el monorepo pnpm.

```bash
cd frontend/web
cp .env.example .env
./run.sh dev       # Next.js con recarga al guardar → http://localhost:3000
./run.sh prod      # imagen compilada (standalone), con service worker
./run.sh stop dev  # o stop prod
```

**Variables de `frontend/web/.env`:**

| Variable | Ejemplo |
|---|---|
| `WEB_HOST_PORT` | `3000` |
| `API_URL` | `http://host.docker.internal:8080`: la API Go vista desde el **servidor** de Next, dentro del contenedor. El navegador nunca la llama: todo pasa por Next. |
| `NEXT_PUBLIC_GOOGLE_MAPS_API_KEY` | API key de Google Maps para web (Maps JavaScript API) |
| `NEXT_PUBLIC_GOOGLE_MAPS_MAP_ID` | Map ID de Google Cloud (*Administración de mapas*), necesario para los marcadores avanzados |

### 3.2 Probar el modo offline

Con la web de producción (el service worker solo se registra ahí): `./run.sh stop dev && ./run.sh prod`, porque las dos usan el puerto 3000.

1. Inicia sesión como admin, con el simulador de vehículos corriendo, y visita el mapa, las alertas y el detalle de un vehículo (así quedan guardados).
2. Apaga la web: `./run.sh stop prod`. Es la forma fiable de probarlo: el modo **Offline** de DevTools no corta la red del service worker.
3. Recarga (F5): las páginas visitadas abren desde el caché, con la última posición y la hora de cada dato, y el aviso de que el tiempo real está caído.
4. Reconoce una alerta: queda "Pendiente de envío".
5. Vuelve a levantar la web (`./run.sh prod`): la alerta se envía, el tiempo real reconecta y los datos se refrescan, sin recargar.

### 3.3 Tests

```bash
cd frontend/web
./run.sh test   # tests y typecheck de web, mobile y shared, dentro del contenedor de la web
```

**E2E (Playwright):**

```bash
cd frontend/web
pnpm e2e   # la primera vez también descarga Chromium
```

---

## 4. Mobile

### 4.1 Archivos de Firebase

| Archivo | Dónde va |
|---|---|
| `google-services.json` (app Android `co.simon.fleet`) | `frontend/mobile/` |
| `GoogleService-Info.plist` (app iOS `co.simon.fleet`) | `frontend/mobile/` |
| Clave de la cuenta de servicio | `backend/firebase-service-account.json` |

Para iOS, además, la clave APNs (`.p8`) se sube en Firebase → *Cloud Messaging*. Ninguno de estos archivos se sube al repositorio.

### 4.2 Configurar y levantar la app

```bash
cd frontend
pnpm install
cd mobile
cp .env.example .env
```

**Variables de `frontend/mobile/.env`:**

| Variable | Ejemplo |
|---|---|
| `EXPO_PUBLIC_API_URL` | `http://localhost:8080` (emulador con `adb reverse`, ver abajo) o la IP del computador en un celular físico |
| `EXPO_PUBLIC_WS_URL` | `ws://localhost:8080/ws` |
| `GOOGLE_MAPS_ANDROID_API_KEY` | API key de Google Maps para Android (Maps SDK for Android, package `co.simon.fleet`). Se escribe en el proyecto nativo: después de cambiarla, `npx expo prebuild --clean && npx expo run:android`. Vacía = el mapa se reemplaza por un aviso y la pestaña Lista sigue funcionando. |
| `GOOGLE_MAPS_IOS_API_KEY` | API key de Google Maps para iOS (Maps SDK for iOS, bundle id `co.simon.fleet`). Igual que la de Android, pero con `npx expo prebuild --clean && npx expo run:ios`. |
**En el emulador de Android** (Android Studio o las *command line tools*, con un AVD creado):

```bash
emulator -avd Pixel_8_API_36 &          # o el AVD que tengas
adb reverse tcp:8080 tcp:8080           # localhost:8080 del emulador → API de tu Mac
adb reverse tcp:8081 tcp:8081           # Metro
npx expo run:android                    # compila el development build y lo instala
```

La primera compilación tarda unos minutos. Después basta con `npx expo start --dev-client`: los cambios de JavaScript se recargan al instante, sin recompilar. Si la app abre en la pantalla *Development servers*, escribe `http://localhost:8081` y toca **Connect**.

> **Celular físico:** en el celular, `localhost` es el propio celular. Pon en `.env` la IP de tu computador en la red Wi-Fi (macOS: `ipconfig getifaddr en0`), conecta el celular a la misma red y usa `npx expo run:android --device`.

**Sin Android Studio:** `npx eas build --profile development --platform android` compila en la nube de Expo y entrega un APK para instalar.

### 4.3 Notificaciones push

Sin `google-services.json` la app compila y funciona igual, solo que no registra el token de push.

1. Con `frontend/mobile/google-services.json` en su lugar (paso 4.1), regenera el proyecto nativo y recompila: `npx expo prebuild --clean && npx expo run:android`. Si la app ya se había compilado sin el archivo, solo `run:android` no basta: la carpeta `android/` no se regenera y la app falla con *"No Firebase App '[DEFAULT]' has been created"*.
2. En `backend/.env` pon `FCM_ENABLED=true`, con `backend/firebase-service-account.json` en su lugar. Aplica el cambio con `./run.sh dev`, que vuelve a crear la API y el worker con el `.env` nuevo (`restart` no relee el `.env`). Los contenedores montan `backend/`, así que `./firebase-service-account.json` se encuentra igual dentro de ellos.
3. Inicia sesión como **admin** y acepta el permiso de notificaciones (Android 13+). La app registra su token en `POST /push-tokens`; al cerrar sesión lo borra.
4. Deja la app en segundo plano o ciérrala, con el simulador de vehículos corriendo. Al abrirse una alerta llega la notificación, y al tocarla se abre la pantalla de alertas.
5. Con la app abierta, la alerta se muestra como un banner dentro de la app, que llega por el WebSocket (FCM no muestra notificaciones con la app en primer plano).

> El emulador de Android recibe push si su imagen trae **Google Play Services** (`google_apis`). En iOS hace falta un celular físico.

### 4.4 Probar la sincronización offline

1. Inicia sesión y abre el mapa.
2. Activa el **modo avión** y quita el túnel (`adb reverse --remove tcp:8080`): la app muestra "Sin conexión" y los últimos datos.
3. Reconoce una alerta: queda pendiente.
4. Desactiva el modo avión y vuelve a crear el túnel (`adb reverse tcp:8080 tcp:8080`): la acción se envía y los datos se refrescan.

### 4.5 Tests

Los unitarios de mobile corren con `./run.sh test` de la web (3.3).

**E2E ([Maestro](https://maestro.mobile.dev))**, con el backend levantado, Metro corriendo y el emulador abierto:

```bash
cd frontend/mobile
pnpm e2e
```

`e2e/run.sh` crea una alerta de prueba, corre los flujos (admin con modo avión y viewer), comprueba en la base que la alerta quedó reconocida y limpia.
