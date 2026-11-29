import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123';

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

test.describe('contacts', () => {
  test('a contact created through the API is listed and found via the contacts filter', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Contact ${stamp}`;

    const createRes = await page.request.post('/api/contacts', {
      data: { name, email: `e2e+${stamp}@example.com` },
    });
    expect(createRes.status(), `POST /api/contacts body: ${await createRes.text()}`).toBe(201);

    await page.click('#nav-contacts');
    await expect(page.locator('#view-contacts')).toBeVisible();

    await page.fill('#contact-filter', name);
    await expect(page.locator('#contact-table-body')).toContainText(name);
  });
});