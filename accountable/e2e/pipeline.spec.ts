import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123';

const CURRENCY = /^\$[\d,]+\.\d{2}$/;

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

async function openPipeline(page: Page) {
  await page.click('#nav-pipeline');
  await expect(page.locator('#view-pipeline')).toBeVisible();
  await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
}

test.describe('pipeline', () => {
  test('pipeline view shows the board and KPI totals via the nav control', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    await openPipeline(page);

    await expect(page.locator('#pipeline-board')).toBeVisible();
    await expect(page.locator('#pipeline-open-value')).toHaveText(CURRENCY);
    await expect(page.locator('#pipeline-expected-value')).toHaveText(CURRENCY);

    expect(pageErrors).toEqual([]);
  });

  test('pipeline KPIs re-render as formatted currency after leaving and returning via nav', async ({ page }) => {
    await signIn(page);
    await openPipeline(page);
    await expect(page.locator('#pipeline-open-value')).toHaveText(CURRENCY);

    // Leave and return through the real nav control so the board is re-rendered.
    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();
    await openPipeline(page);

    await expect.poll(async () => (await page.locator('#pipeline-open-value').textContent()) ?? '')
      .toMatch(CURRENCY);
    await expect(page.locator('#pipeline-expected-value')).toHaveText(CURRENCY);
  });
});
