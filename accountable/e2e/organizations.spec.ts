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
  await expect(page.locator('#section-organizations')).toHaveClass(/active/);
  await expect(page.locator('#view-organizations')).toBeVisible();
}

test.describe('organizations', () => {
  test('an organization created through the API is listed and found via the organizations filter', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Org ${stamp}`;

    const createRes = await page.request.post('/api/organizations', { data: { name, industry: 'Software' } });
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);

    await openOrganizations(page);
    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body')).toContainText(name);
  });

  test('editing an organization updates its row in the organizations table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Edit Org ${stamp}`;
    const renamed = `E2E Renamed Org ${stamp}`;

    const seedRes = await page.request.post('/api/organizations', { data: { name, industry: 'Retail' } });
    expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    const updateRes = await page.request.put(`/api/organizations/${seeded.id}`, {
      data: { name: renamed, industry: 'Retail' },
    });
    expect(updateRes.status(), `PUT /api/organizations/${seeded.id} body: ${await updateRes.text()}`).toBe(200);

    await openOrganizations(page);
    await page.fill('#org-filter', renamed);
    await expect(page.locator('#org-table-body')).toContainText(renamed);
    await expect(page.locator('#org-table-body')).not.toContainText(name);
  });

  test('deleting an organization removes it from the organizations table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Delete Org ${stamp}`;

    const seedRes = await page.request.post('/api/organizations', { data: { name } });
    expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    await openOrganizations(page);
    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body')).toContainText(name);

    const deleteRes = await page.request.delete(`/api/organizations/${seeded.id}`);
    expect([200, 204], `DELETE /api/organizations/${seeded.id} status`).toContain(deleteRes.status());

    await page.reload();
    await expect(page.locator('#app-shell')).toBeVisible();
    await openOrganizations(page);
    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body')).not.toContainText(name);
  });
});
