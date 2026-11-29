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

async function openOrganizations(page: Page) {
  await page.click('#nav-organizations');
  await expect(page.locator('#view-organizations')).toBeVisible();
  await expect(page.locator('#section-organizations')).toHaveClass(/active/);
}

test.describe('organizations', () => {
  test('an organization created through the API is listed and found via the organizations filter', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Org ${stamp}`;

    const createRes = await page.request.post('/api/organizations', {
      data: { name },
    });
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);

    await openOrganizations(page);
    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body')).toContainText(name);

    expect(pageErrors).toEqual([]);
  });

  test('an organization can be edited and the filter shows the new name', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Org Edit ${stamp}`;
    const renamed = `E2E Org Renamed ${stamp}`;

    const createRes = await page.request.post('/api/organizations', { data: { name } });
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    const updateRes = await page.request.put(`/api/organizations/${created.id}`, {
      data: { name: renamed },
    });
    expect(updateRes.status(), `PUT /api/organizations body: ${await updateRes.text()}`).toBe(200);

    await openOrganizations(page);
    await page.fill('#org-filter', renamed);
    await expect(page.locator('#org-table-body')).toContainText(renamed);

    await page.fill('#org-filter', name);
    await expect(page.locator('#org-table-body tr', { hasText: name })).toHaveCount(0);

    expect(pageErrors).toEqual([]);
  });

  test('deleting the last matching organization leaves the table empty for that filter', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));
    // Accept any confirm() prompt the Delete button may raise.
    page.on('dialog', (dialog) => dialog.accept());

    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Org Delete ${stamp}`;

    const createRes = await page.request.post('/api/organizations', { data: { name } });
    expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);

    await openOrganizations(page);
    await page.fill('#org-filter', name);
    const row = page.locator('#org-table-body tr', { hasText: name });
    await expect(row).toHaveCount(1);

    await row.locator('.org-delete').click();

    await expect(page.locator('#org-table-body tr', { hasText: name })).toHaveCount(0);
    await expect(page.locator('#org-table-body')).not.toContainText(name);

    expect(pageErrors).toEqual([]);
  });
});
