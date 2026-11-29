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

async function openDeals(page: Page) {
  await page.click('#nav-deals');
  await expect(page.locator('#view-deals')).toBeVisible();
  await expect(page.locator('#section-deals')).toHaveClass(/active/);
}

async function createOrgViaApi(page: Page, name: string): Promise<number> {
  const res = await page.request.post('/api/organizations', { data: { name } });
  expect(res.status(), `POST /api/organizations body: ${await res.text()}`).toBe(201);
  const body = await res.json();
  return body.id as number;
}

test.describe('deals', () => {
  test('creating a deal via the form adds it to the deals table', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    const stamp = Date.now();
    const title = `E2E Form Deal ${stamp}`;
    await createOrgViaApi(page, `E2E Deal Org ${stamp}`);

    await openDeals(page);
    await expect(page.locator('#deal-org-select option')).not.toHaveCount(0);

    // Title is the text input in the deals view that is neither the filter nor a number field.
    await page
      .locator('#view-deals input:not(#deal-filter):not([type="number"]):not([type="hidden"]):not([type="search"])')
      .first()
      .fill(title);
    await page.locator('#view-deals input[type="number"]').first().fill('1500');
    await page.locator('#deal-org-select').selectOption({ index: 1 });
    await page.locator('#deal-stage').selectOption({ index: 0 });
    await page.locator('#view-deals button[type="submit"]').first().click();

    await expect(page.locator('#deal-table-body')).toContainText(title);
    expect(pageErrors).toEqual([]);
  });

  test('a late open deal is visually distinct in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const orgId = await createOrgViaApi(page, `E2E Late Org ${stamp}`);

    const onTime = `E2E On Time ${stamp}`;
    const late = `E2E Late ${stamp}`;
    const day = 86400000;
    const future = new Date(Date.now() + 30 * day).toISOString().slice(0, 10);
    const past = new Date(Date.now() - 30 * day).toISOString().slice(0, 10);

    const r1 = await page.request.post('/api/deals', {
      data: { name: onTime, org_id: orgId, stage: 'New', value_cents: 100000, close_date: future },
    });
    expect(r1.status(), `POST /api/deals body: ${await r1.text()}`).toBe(201);
    const r2 = await page.request.post('/api/deals', {
      data: { name: late, org_id: orgId, stage: 'New', value_cents: 100000, close_date: past },
    });
    expect(r2.status(), `POST /api/deals body: ${await r2.text()}`).toBe(201);

    await openDeals(page);
    // Both names share the stamp, so one filter shows both rows.
    await page.fill('#deal-filter', String(stamp));
    const lateRow = page.locator('#deal-table-body tr', { hasText: late });
    const onTimeRow = page.locator('#deal-table-body tr', { hasText: onTime });
    await expect(lateRow).toBeVisible();
    await expect(onTimeRow).toBeVisible();

    const lateClass = (await lateRow.getAttribute('class')) ?? '';
    const onTimeClass = (await onTimeRow.getAttribute('class')) ?? '';
    expect(lateClass).not.toEqual(onTimeClass);
  });

  test('a deal created through the API is listed in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const orgId = await createOrgViaApi(page, `E2E API Org ${stamp}`);
    const name = `E2E API Deal ${stamp}`;

    const res = await page.request.post('/api/deals', {
      data: { name, org_id: orgId, stage: 'New', value_cents: 50000 },
    });
    expect(res.status(), `POST /api/deals body: ${await res.text()}`).toBe(201);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    await expect(page.locator('#deal-table-body')).toContainText(name);
  });

  test('deal value is formatted as currency in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const orgId = await createOrgViaApi(page, `E2E Money Org ${stamp}`);
    const name = `E2E Money Deal ${stamp}`;

    const res = await page.request.post('/api/deals', {
      data: { name, org_id: orgId, stage: 'New', value_cents: 123456 },
    });
    expect(res.status(), `POST /api/deals body: ${await res.text()}`).toBe(201);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    const row = page.locator('#deal-table-body tr', { hasText: name });
    await expect(row).toContainText('$1,234.56');
  });

  test('editing a deal via the API updates its stage and is reflected in the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const orgId = await createOrgViaApi(page, `E2E Edit Deal Org ${stamp}`);
    const name = `E2E Edit Deal ${stamp}`;

    const created = await page.request.post('/api/deals', {
      data: { name, org_id: orgId, stage: 'New', value_cents: 20000 },
    });
    expect(created.status(), `POST /api/deals body: ${await created.text()}`).toBe(201);
    const { id } = await created.json();

    const updated = await page.request.put(`/api/deals/${id}`, {
      data: { name, org_id: orgId, stage: 'Won', value_cents: 20000 },
    });
    expect(updated.status(), `PUT /api/deals/${id} body: ${await updated.text()}`).toBe(200);

    await openDeals(page);
    await page.fill('#deal-filter', name);
    const row = page.locator('#deal-table-body tr', { hasText: name });
    await expect(row).toContainText('Won');
  });

  test('deleting a deal removes it from the deals table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const orgId = await createOrgViaApi(page, `E2E Delete Deal Org ${stamp}`);
    const name = `E2E Delete Deal ${stamp}`;

    const created = await page.request.post('/api/deals', {
      data: { name, org_id: orgId, stage: 'New', value_cents: 10000 },
    });
    expect(created.status(), `POST /api/deals body: ${await created.text()}`).toBe(201);
    const { id } = await created.json();

    const del = await page.request.delete(`/api/deals/${id}`);
    expect(del.ok(), `DELETE /api/deals/${id} status ${del.status()}`).toBeTruthy();

    await openDeals(page);
    await page.fill('#deal-filter', name);
    await expect(page.locator('#deal-table-body')).not.toContainText(name);
  });
});
