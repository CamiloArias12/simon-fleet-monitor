// E2E helpers: login through the real form and SQL fixtures in the dev Postgres container. The fixture vehicle has
// no device, so the worker never touches its alert while a test runs.
import { execFileSync } from 'node:child_process';
import { expect, type Page } from '@playwright/test';

export const admin = { email: 'admin@simon.co', password: 'Admin123!' };
export const viewer = { email: 'viewer@simon.co', password: 'Viewer123!' };
export const fixtureVehicle = { name: 'Vehículo E2E', plate: 'E2E001' };
export const sessions = { admin: 'e2e/.auth/admin.json', viewer: 'e2e/.auth/viewer.json' };

const dbContainer = process.env.E2E_DB_CONTAINER ?? 'simon-fleet-db-dev';

export function sql(query: string): string {
  return execFileSync('docker', ['exec', '-i', dbContainer, 'sh', '-c', 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qAt -v ON_ERROR_STOP=1'], {
    input: query,
    encoding: 'utf8',
  }).trim();
}

export function createOpenAlert(): string {
  return sql(`
    INSERT INTO vehicles (id, name, plate, tank_capacity_liters, created_at, updated_at)
    VALUES (gen_random_uuid(), '${fixtureVehicle.name}', '${fixtureVehicle.plate}', 60, now(), now())
    ON CONFLICT (plate) DO NOTHING;
    UPDATE alerts SET status = 'resolved', resolved_at = now(), updated_at = now()
    WHERE vehicle_id = (SELECT id FROM vehicles WHERE plate = '${fixtureVehicle.plate}') AND status <> 'resolved';
    INSERT INTO alerts (id, vehicle_id, type, severity, status, message, autonomy_minutes, consumption_lph, fuel_liters, created_at, updated_at)
    SELECT gen_random_uuid(), id, 'low_fuel', 'warning', 'open', 'e2e', 40, 12, 8, now(), now()
    FROM vehicles WHERE plate = '${fixtureVehicle.plate}'
    RETURNING id;`).split('\n').find((line) => /^[0-9a-f-]{36}$/.test(line))!;
}

export function removeFixtures() {
  sql(`DELETE FROM vehicles WHERE plate = '${fixtureVehicle.plate}';`);
}

export function alertStatus(id: string): string {
  return sql(`SELECT status FROM alerts WHERE id = '${id}';`);
}

export async function login(page: Page, user: { email: string; password: string }) {
  await page.goto('/login');
  await page.locator('input[name="email"]').fill(user.email);
  await page.locator('input[name="password"]').fill(user.password);
  await page.getByRole('button', { name: /Ingresar/ }).click();
  await expect(page).not.toHaveURL(/\/login/);
}
