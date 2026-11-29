// E2E flows the evaluation cares about: admin sees the live fleet, a viewer gets masked serials and no alerts, and
// an alert acknowledged offline is queued and sent when the connection comes back.
import { expect, test } from '@playwright/test';
import { alertStatus, createOpenAlert, fixtureVehicle, removeFixtures, sessions } from './support';

const fullSerial = /DEV-\d{4}-[A-Z0-9]{4}/;
const maskedSerial = /DEV-\*{4}-[A-Z0-9]{4}/;

test.afterAll(removeFixtures);

test.describe('admin', () => {
  test.use({ storageState: sessions.admin });

  test('sees the live fleet with full device serials', async ({ page }) => {
    await page.goto('/');

    await expect(page.getByText(fullSerial).first()).toBeVisible();
    await expect(page.getByRole('link', { name: /Alertas/ })).toBeVisible();
  });

  test('acknowledging an alert offline is sent when the connection comes back', async ({ page, context }) => {
    const alertId = createOpenAlert();
    await page.goto('/alerts');
    const card = page.getByRole('listitem').filter({ hasText: fixtureVehicle.name });
    await expect(card.getByRole('button', { name: 'Reconocer' })).toBeVisible();

    await context.setOffline(true);
    await expect(page.getByText(/Sin conexión/).first()).toBeVisible();
    await card.getByRole('button', { name: 'Reconocer' }).click();

    await expect(card.getByText('Pendiente de envío')).toBeVisible();
    expect(alertStatus(alertId)).toBe('open');

    await context.setOffline(false);
    await expect(card.getByText(/Vista/)).toBeVisible({ timeout: 15_000 });
    await expect.poll(() => alertStatus(alertId), { timeout: 10_000 }).toBe('acknowledged');
  });
});

test.describe('viewer', () => {
  test.use({ storageState: sessions.viewer });

  test('gets masked serials and cannot open alerts', async ({ page }) => {
    await page.goto('/');

    await expect(page.getByText(maskedSerial).first()).toBeVisible();
    await expect(page.getByText(fullSerial)).toHaveCount(0);
    await expect(page.getByRole('link', { name: /Alertas/ })).toHaveCount(0);

    await page.goto('/alerts');
    await expect(page).toHaveURL(/\/$/);
  });
});
