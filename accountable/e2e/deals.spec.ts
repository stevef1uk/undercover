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

async function openDeals(page: Page) {
  await page.click('#nav-deals');
  await expect(page.locator('#section-deals')).toHaveClass(/active/);
  await expect(page.locator('#view-deals')).toBeVisible();
}

test.describe('deals', () => {
  // The current UI has no "add deal" form (only org/stage selects), so creation
  // is seeded through the API and the form path is deferred.
  test.fixme('creating a deal via the form adds it to the deals table', async () => {
    // Blocked: index.html has no deal title/value/submit controls yet.
  });

  test('a deal created through the API is listed in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Deal ${stamp}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'New', value_cents: 150000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    await expect(page.locator('#deal-table-body')).toContainText(name);
  });

  test('deal value is formatted as currency in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Currency Deal ${stamp}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'New', value_cents: 123450 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    const row = page.locator('#deal-table-body tr', { hasText: name });
    await expect(row).toContainText('$1,234.50');
  });

  // The UI does not yet mark late open deals with a highlight class.
  test.fixme('a late open deal is visually distinct in the deals table', async () => {
    // Blocked: no late/overdue highlight class is rendered by app.js for deal rows.
  });

  test('editing a deal via the API updates its stage and is reflected in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Edit Deal ${stamp}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'New', value_cents: 10000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    const updateRes = await page.request.put(`/api/deals/${created.id}`, {
      data: { name, stage: 'Won', value_cents: 10000 },
    });
    expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBeLessThan(300);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    await expect(page.locator('#deal-table-body tr', { hasText: name })).toContainText('Won');
  });

  test('deleting a deal removes it from the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Delete Deal ${stamp}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'New', value_cents: 5000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    await openDeals(page);
    await page.fill('#deal-filter', name);
    const row = page.locator('#deal-table-body tr', { hasText: name });
    await expect(row).toBeVisible();

    await row.locator(`button.deal-delete[data-id="${created.id}"]`).click();
    await expect(page.locator('#deal-table-body')).not.toContainText(name);
  });
});
