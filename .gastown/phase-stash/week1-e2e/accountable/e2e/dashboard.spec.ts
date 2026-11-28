import { test, expect } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123';

async function signIn(page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

test.describe('dashboard', () => {
  test('navigating to the dashboard shows the KPI numbers', async ({ page }) => {
    await signIn(page);

    // Leave the dashboard and come back through the real nav control.
    await page.click('#nav-organizations');
    await expect(page.locator('#view-organizations')).toBeVisible();

    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();

    for (const id of [
      '#dash-expected-revenue',
      '#dash-won-month',
      '#dash-open-value',
      '#dash-open-count',
    ]) {
      await expect(page.locator(id)).toBeVisible();
      // Every KPI is rendered with content (currency or count), never left blank.
      await expect(page.locator(id)).not.toHaveText('');
    }

    // The stage chart and totals containers are rendered by app.js; the chart
    // may have no visible bars for empty stages, so assert presence in the DOM.
    await expect(page.locator('#dash-stage-chart')).toBeAttached();
    await expect(page.locator('#dash-stage-totals')).toBeAttached();
  });

  test('dashboard currency KPIs are formatted as USD', async ({ page }) => {
    await signIn(page);

    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();

    // money() in app.js renders cents as "$<number>".
    await expect(page.locator('#dash-open-value')).toHaveText(/^\$[\d,]+$/);
    await expect(page.locator('#dash-expected-revenue')).toHaveText(/^\$[\d,]+$/);
    await expect(page.locator('#dash-won-month')).toHaveText(/^\$[\d,]+$/);
  });
});