import { test, expect } from '@playwright/test';

test.describe('organizations', () => {
  test('creating an organization via the form adds it to the organizations table', async ({ page }) => {
    const stamp = Date.now();
    const name = `E2E Org Form ${stamp}`;

    await page.goto('/');
    await page.click('#nav-organizations');
    await expect(page.locator('#section-organizations')).toHaveClass(/active/);

    await page.fill('#organization-name', name);
    await page.fill('#organization-industry', 'Software');
    await page.fill('#organization-website', `https://e2e-${stamp}.example.com`);

    // Wait for the POST so a server-side rejection is reported with its body.
    const [createRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith('/api/organizations') && r.request().method() === 'POST'),
      page.click('#organization-submit'),
    ]);
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);

    await expect(page.locator('#organization-error')).toHaveText('');
    await expect(page.locator('#organizations-tbody')).toContainText(name);
    await expect(page.locator('#organizations-empty')).toHaveClass(/hidden/);
  });

  test('editing an organization updates its row in the organizations table', async ({ page, request }) => {
    const stamp = Date.now();
    const name = `E2E Edit Org ${stamp}`;
    const renamed = `E2E Renamed Org ${stamp}`;

    const seedRes = await request.post('/api/organizations', { data: { name, industry: 'Retail' } });
    expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    await page.goto('/');
    await page.click('#nav-organizations');
    await expect(page.locator('#section-organizations')).toHaveClass(/active/);

    const row = page.locator('#organizations-tbody tr', { hasText: name });
    await expect(row).toHaveCount(1);
    await row.getByRole('button', { name: 'Edit' }).click();

    await expect(page.locator('#organization-id')).toHaveValue(String(seeded.id));
    await expect(page.locator('#organization-name')).toHaveValue(name);
    await page.fill('#organization-name', renamed);

    const [updateRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(`/api/organizations/${seeded.id}`) && r.request().method() === 'PUT'),
      page.click('#organization-submit'),
    ]);
    expect(updateRes.status(), `PUT /api/organizations body: ${await updateRes.text()}`).toBe(200);

    await expect(page.locator('#organizations-tbody')).toContainText(renamed);
    await expect(page.locator('#organizations-tbody')).not.toContainText(name);
  });

  test('deleting an organization removes it and the empty state appears when none remain', async ({ page, request }) => {
    const stamp = Date.now();
    const name = `E2E Delete Org ${stamp}`;

    const seedRes = await request.post('/api/organizations', { data: { name } });
    expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    await page.goto('/');
    await page.click('#nav-organizations');
    await expect(page.locator('#section-organizations')).toHaveClass(/active/);

    const row = page.locator('#organizations-tbody tr', { hasText: name });
    await expect(row).toHaveCount(1);

    // The delete button asks for confirmation via window.confirm; accept it.
    page.once('dialog', (dialog) => dialog.accept());
    const [deleteRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(`/api/organizations/${seeded.id}`) && r.request().method() === 'DELETE'),
      row.getByRole('button', { name: 'Delete' }).click(),
    ]);
    expect(deleteRes.status(), `DELETE /api/organizations body: ${await deleteRes.text()}`).toBe(204);

    await expect(page.locator('#organizations-tbody')).not.toContainText(name);

    // Other specs share the server and may leave organizations behind, so
    // deterministically serve an empty list to check the empty-state display.
    await page.route('**/api/organizations', (route) => {
      if (route.request().method() === 'GET') {
        return route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
      }
      return route.continue();
    });
    await page.reload();
    await page.click('#nav-organizations');
    await expect(page.locator('#organizations-tbody tr')).toHaveCount(0);
    await expect(page.locator('#organizations-empty')).not.toHaveClass(/hidden/);
  });
});