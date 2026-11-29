#!/bin/bash
# Mobile E2E with Maestro on the running emulator: creates a fixture alert on a vehicle without devices (the worker
# never touches it), runs the flows, checks the alert was acknowledged in the database and removes the fixture.
set -euo pipefail
cd "$(dirname "$0")"

DB_CONTAINER=${E2E_DB_CONTAINER:-simon-fleet-db-dev}
PLATE=E2E001
sql() { docker exec -i "$DB_CONTAINER" sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qAt -v ON_ERROR_STOP=1'; }
cleanup() {
  adb shell cmd connectivity airplane-mode disable >/dev/null 2>&1 || true
  echo "DELETE FROM vehicles WHERE plate = '$PLATE';" | sql
}
trap cleanup EXIT

ALERT_ID=$(sql <<SQL | grep -E '^[0-9a-f-]{36}$'
INSERT INTO vehicles (id, name, plate, tank_capacity_liters, created_at, updated_at)
VALUES (gen_random_uuid(), 'Vehículo E2E', '$PLATE', 60, now(), now()) ON CONFLICT (plate) DO NOTHING;
INSERT INTO alerts (id, vehicle_id, type, severity, status, message, autonomy_minutes, consumption_lph, fuel_liters, created_at, updated_at)
SELECT gen_random_uuid(), id, 'low_fuel', 'warning', 'open', 'e2e', 40, 12, 8, now(), now() FROM vehicles WHERE plate = '$PLATE'
RETURNING id;
SQL
)

maestro test -e ALERT_ID="$ALERT_ID" admin.yaml viewer.yaml

STATUS=$(echo "SELECT status FROM alerts WHERE id = '$ALERT_ID';" | sql)
if [ "$STATUS" != "acknowledged" ]; then
  echo "alert $ALERT_ID is '$STATUS' in the database, expected 'acknowledged'" >&2
  exit 1
fi
echo "alert $ALERT_ID acknowledged in the database"
