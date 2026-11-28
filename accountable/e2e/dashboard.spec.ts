import { test, expect } from '@playwright/test';

test.describe('dashboard', () => {
  test('dashboard organization count matches the organizations API', async ({ page, request }) => {
    const stamp = Date.now();

    // Seed an organization so the dashboard has at least one real record to count.
    const orgRes = await request.post('/api/organizations', { data: { name: `E2E Dash Org ${stamp}` } });
    expect(orgRes.status()).toBe(201);

    // Other specs run in parallel and may add organizations. The dashboard only
    // loads data on page load, so reload each poll attempt and compare the
    // freshly rendered count with the count the API reports at that moment.
    await expect.poll(async () => {
      await page.goto('/');
      await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
      const listRes = await request.get('/api/organizations');
      const orgs = await listRes.json();
      const expected = String(Array.isArray(orgs) ? orgs.length : -1);
      await expect(page.locator('#summary-organizations-count')).not.toHaveText('0', { timeout: 1000 }).catch(() => {});
      const shown = (await page.textContent('#summary-organizations-count')) || '';
      return shown.trim() === expected;
    }, { timeout: 15000, intervals: [250, 500, 1000] }).toBe(true);
  });

  test('dashboard summary cards render numeric values', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('#dashboard-summary')).toBeVisible();

    for (const id of ['#summary-organizations-count', '#summary-contacts-count', '#summary-deals-open-count']) {
      await expect(page.locator(id)).toHaveText(/^\d+$/);
    }
    await expect(page.locator('#summary-deals-value')).toHaveText(/^[\d,]+\.\d{2}$/);
  });
});