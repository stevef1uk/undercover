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

async function openOrganizations(page: Page) {
  await page.click('#nav-organizations');
  await expect(page.locator('#view-organizations')).toBeVisible();
  await expect(page.locator('#section-organizations')).toHaveClass(/active/);
}

test.describe('organizations', () => {
  test('an organization created through the API is listed and found via the organizations filter', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Org ${stamp}`;

    const createRes = await page.request.post('/api/organizations', {
      data: { name },
    });
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);

    await openOrganizations(page);
    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body')).toContainText(name);

    expect(pageErrors).toEqual([]);
  });
});