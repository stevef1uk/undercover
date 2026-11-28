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

  test('creating a deal increases the open deal count and open deal value', async ({ page, request }) => {
    const stamp = Date.now();
    const parseMoney = (text: string | null) => Number((text || '0').replace(/,/g, '').trim());

    await page.goto('/');
    await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
    const beforeCount = Number(((await page.textContent('#summary-deals-open-count')) || '0').trim());
    const beforeValue = parseMoney(await page.textContent('#summary-deals-value'));

    const createRes = await request.post('/api/deals', {
      data: { name: `E2E Dash Deal ${stamp}`, stage: 'New', value_cents: 123400 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    // Other specs run in parallel, so require at least the increase from this deal.
    await expect.poll(async () => {
      await page.goto('/');
      return Number(((await page.textContent('#summary-deals-open-count')) || '0').trim());
    }, { timeout: 15000, intervals: [250, 500, 1000] }).toBeGreaterThan(beforeCount);

    await expect.poll(async () => {
      await page.goto('/');
      return parseMoney(await page.textContent('#summary-deals-value'));
    }, { timeout: 15000, intervals: [250, 500, 1000] }).toBeGreaterThanOrEqual(beforeValue + 1234);
  });

  test('a follow-up activity appears in the Dashboard follow-ups list', async ({ page, request }) => {
    const stamp = Date.now();
    const description = `E2E Dash Follow-up ${stamp}`;

    const createRes = await request.post('/api/activities', {
      data: {
        type: 'call',
        description,
        happened_at: new Date().toISOString(),
        follow_up: '2030-02-01',
      },
    });
    expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);

    await page.goto('/');
    await expect(page.locator('#dashboard-followups-list')).toContainText(description);
    await expect(page.locator('#dashboard-followups-empty')).toHaveClass(/hidden/);
  });
});