import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123'; // allow-secret: demo teammate seed password defined in SPEC.md/backend.md (test fixture, not a real credential)

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

// Parses "$1,234.56" into cents.
async function readCents(page: Page, id: string): Promise<number> {
  const text = (await page.locator(id).textContent()) ?? '';
  return Math.round(Number(text.replace(/[$,]/g, '')) * 100);
}

async function readCount(page: Page, id: string): Promise<number> {
  const text = (await page.locator(id).textContent()) ?? '';
  return parseInt(text.replace(/,/g, ''), 10);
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

    // The stage totals container is rendered by app.js; assert presence in the DOM.
    await expect(page.locator('#dash-stage-totals')).toBeAttached();
  });

  test('dashboard currency KPIs are formatted as USD', async ({ page }) => {
    await signIn(page);

    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();

    // money() in app.js renders cents as "$<number>".
    await expect(page.locator('#dash-open-value')).toHaveText(/^\$[\d,]+\.\d{2}$/);
    await expect(page.locator('#dash-expected-revenue')).toHaveText(/^\$[\d,]+\.\d{2}$/);
    await expect(page.locator('#dash-won-month')).toHaveText(/^\$[\d,]+\.\d{2}$/);
  });

  test('creating an open deal changes the open pipeline KPIs on the dashboard', async ({ page }) => {
    await signIn(page);

    // Only collect errors from the authenticated dashboard flow. The app
    // probes /api/auth/me before sign-in, which is an expected 401.
    const errors: string[] = [];
    page.on('pageerror', (e) => errors.push(e.message));
    page.on('console', (m) => {
      if (m.type() === 'error') errors.push(m.text());
    });

    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();

    const beforeValue = await readCents(page, '#dash-open-value');
    const beforeCount = await readCount(page, '#dash-open-count');

    // Create an open deal for the signed-in session (same browser context, so the
    // session cookie authenticates the request).
    const stamp = Date.now();
    const dealAmount = 123450; // cents
    const createRes = await page.request.post('/api/deals', {
      data: { name: `E2E Dashboard Deal ${stamp}`, stage: 'New', value_cents: dealAmount },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    // Re-enter the dashboard through the real nav control so KPIs reload.
    await page.click('#nav-organizations');
    await expect(page.locator('#view-organizations')).toBeVisible();
    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();

    // Other specs run in parallel against the same SQLite DB, so the open count
    // and value can rise by more than this test's own deal. Assert the delta is
    // at least our deal's contribution, relative to the values read before create.
    await expect.poll(() => readCount(page, '#dash-open-count')).toBeGreaterThanOrEqual(beforeCount + 1);
    await expect.poll(() => readCents(page, '#dash-open-value')).toBeGreaterThanOrEqual(beforeValue + dealAmount);

    expect(errors, `console/page errors: ${errors.join('; ')}`).toEqual([]);
  });
});