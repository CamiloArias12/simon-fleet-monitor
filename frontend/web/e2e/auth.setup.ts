// Logs in once per role and saves the session for the tests: the API allows few logins per IP, so a saved session
// that still opens the dashboard is reused instead of logging in again.
import { existsSync } from 'node:fs';
import { expect, test as setup } from '@playwright/test';
import { admin, login, sessions, viewer } from './support';

for (const [role, user] of [['admin', admin], ['viewer', viewer]] as const) {
  setup(`session for ${role}`, async ({ browser }) => {
    const file = sessions[role];
    if (existsSync(file)) {
      const context = await browser.newContext({ storageState: file });
      const page = await context.newPage();
      await page.goto('/');
      const valid = !page.url().includes('/login');
      await context.close();
      if (valid) return;
    }
    const context = await browser.newContext();
    const page = await context.newPage();
    await login(page, user);
    await expect(page).toHaveURL(/\/$/);
    await context.storageState({ path: file });
    await context.close();
  });
}
