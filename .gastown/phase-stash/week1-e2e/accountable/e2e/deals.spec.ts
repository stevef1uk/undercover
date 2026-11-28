import { test, expect } from '@playwright/test';

test.describe('deals', () => {
  test('creating a deal via the form adds it to the deals table', async ({ page }) => {
    const stamp = Date.now();
    const title = `E2E Deal ${stamp}`;

    await page.goto('/');
    await page.click('#nav-deals');
    await expect(page.locator('#section-deals')).toHaveClass(/active/);

    await page.fill('#deal-title', title);
    await page.fill('#deal-value', '1500');
    await page.selectOption('#deal-stage', 'prospecting');

    // Wait for the POST so a server-side rejection is reported with its body.
    const [createRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith('/api/deals') && r.request().method() === 'POST'),
      page.click('#deal-submit'),
    ]);
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    await expect(page.locator('#deal-error')).toHaveText('');
    await expect(page.locator('#deals-tbody')).toContainText(title);
    await expect(page.locator('#deals-empty')).toHaveClass(/hidden/);
  });

  test('deal value is formatted as currency in the deals table', async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E Currency Deal ${stamp}`;

    const createRes = await request.post('/api/deals', {
      data: { name: title, stage: 'New', value_cents: 123450 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    await page.goto('/');
    await page.click('#nav-deals');
    await expect(page.locator('#section-deals')).toHaveClass(/active/);

    const row = page.locator('#deals-tbody tr', { hasText: title });
    await expect(row).toHaveCount(1);
    await expect(row.locator('td').nth(3)).toHaveText(/^[\d,]+\.\d{2}$/);
    await expect(row.locator('td').nth(3)).toHaveText('1,234.50');
  });

  test('a late open deal is visually distinct in the deals table', async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E Late Deal ${stamp}`;

    const createRes = await request.post('/api/deals', {
      data: { name: title, stage: 'Qualified', value_cents: 50000, close_date: '2020-01-01' },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    await page.goto('/');
    await page.click('#nav-deals');
    await expect(page.locator('#section-deals')).toHaveClass(/active/);

    const row = page.locator('#deals-tbody tr', { hasText: title });
    await expect(row).toHaveCount(1);
    await expect(row).toHaveClass(/late/);
  });

  test('editing a deal via the API updates its stage and is reflected in the deals table', async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E Edit Deal ${stamp}`;

    const createRes = await request.post('/api/deals', {
      data: { name: title, stage: 'New', value_cents: 10000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    const updateRes = await request.put(`/api/deals/${created.id}`, {
      data: { name: title, stage: 'Won', value_cents: 20000 },
    });
    expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBe(200);

    const listRes = await request.get('/api/deals');
    const deals = await listRes.json();
    const found = deals.find((d: { id: number }) => d.id === created.id);
    expect(found).toBeDefined();
    expect(found.stage).toBe('Won');
    expect(found.value_cents).toBe(20000);

    await page.goto('/');
    await page.click('#nav-deals');
    await expect(page.locator('#deals-tbody')).toContainText(title);
  });

  test('deleting a deal removes it from the deals table', async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E Delete Deal ${stamp}`;

    const createRes = await request.post('/api/deals', {
      data: { name: title, stage: 'New', value_cents: 5000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    await page.goto('/');
    await page.click('#nav-deals');
    await expect(page.locator('#section-deals')).toHaveClass(/active/);

    const row = page.locator('#deals-tbody tr', { hasText: title });
    await expect(row).toHaveCount(1);

    const [deleteRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(`/api/deals/${created.id}`) && r.request().method() === 'DELETE'),
      row.getByRole('button', { name: 'Delete' }).click(),
    ]);
    expect(deleteRes.status(), `DELETE /api/deals body: ${await deleteRes.text()}`).toBe(204);

    await expect(page.locator('#deals-tbody')).not.toContainText(title);
  });
});