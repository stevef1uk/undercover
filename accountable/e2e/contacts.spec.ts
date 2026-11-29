import { test, expect, Page, APIResponse } from '@playwright/test';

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

async function openContacts(page: Page) {
  await page.click('#nav-contacts');
  await expect(page.locator('#view-contacts')).toBeVisible();
  await expect(page.locator('#section-contacts')).toHaveClass(/active/);
}

async function expectOk(res: APIResponse, label: string, want: number) {
  expect(res.status(), `${label} body: ${await res.text()}`).toBe(want);
}

// Returns contacts matching a status filter; "" means All (no status param).
async function listByStatus(page: Page, status: string): Promise<{ name: string; status: string }[]> {
  const res = await page.request.get(
    '/api/contacts' + (status ? `?status=${encodeURIComponent(status)}` : ''),
  );
  await expectOk(res, 'GET /api/contacts', 200);
  return res.json();
}

test.describe('contacts', () => {
  test('a contact created through the API is listed and found via the contacts filter', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Contact ${stamp}`;

    const createRes = await page.request.post('/api/contacts', {
      data: { name, email: `e2e+${stamp}@example.com` },
    });
    await expectOk(createRes, 'POST /api/contacts', 201);

    await openContacts(page);
    await page.fill('#contact-filter', name);
    await expect(page.locator('#contact-table-body')).toContainText(name);
  });

  test('status filter returns only Lead, Qualified or Customer contacts, and All returns every status', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const made: Record<string, string> = {};
    for (const status of ['lead', 'qualified', 'customer']) {
      const name = `E2E ${status} ${stamp}`;
      made[status] = name;
      const res = await page.request.post('/api/contacts', {
        data: { name, email: `${status}+${stamp}@example.com`, status },
      });
      await expectOk(res, `POST /api/contacts (${status})`, 201);
    }

    for (const status of ['lead', 'qualified', 'customer']) {
      const rows = await listByStatus(page, status);
      expect(rows.some((r) => r.name === made[status])).toBe(true);
      expect(rows.every((r) => r.status === status)).toBe(true);
    }

    const all = await listByStatus(page, '');
    expect(all.some((r) => r.name === made.lead)).toBe(true);
    expect(all.some((r) => r.name === made.qualified)).toBe(true);
    expect(all.some((r) => r.name === made.customer)).toBe(true);
  });

  test('an edited contact shows its new name and status in the contacts table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Contact Edit ${stamp}`;
    const renamed = `E2E Contact Renamed ${stamp}`;

    const createRes = await page.request.post('/api/contacts', {
      data: { name, email: `edit+${stamp}@example.com`, status: 'lead' },
    });
    await expectOk(createRes, 'POST /api/contacts', 201);
    const created = await createRes.json();

    const updateRes = await page.request.put(`/api/contacts/${created.id}`, {
      data: { name: renamed, email: `edit+${stamp}@example.com`, status: 'qualified' },
    });
    await expectOk(updateRes, 'PUT /api/contacts', 200);

    await openContacts(page);
    await page.fill('#contact-filter', name);
    await expect(page.locator('#contact-table-body tr', { hasText: name })).toHaveCount(0);

    await page.fill('#contact-filter', renamed);
    await expect(page.locator('#contact-table-body')).toContainText(renamed);

    const qualified = await listByStatus(page, 'qualified');
    expect(qualified.some((r) => r.name === renamed)).toBe(true);
  });

  test('a deleted contact disappears from the contacts table', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Contact Delete ${stamp}`;

    const createRes = await page.request.post('/api/contacts', {
      data: { name, email: `delete+${stamp}@example.com` },
    });
    await expectOk(createRes, 'POST /api/contacts', 201);
    const created = await createRes.json();

    await openContacts(page);
    await page.fill('#contact-filter', name);
    await expect(page.locator('#contact-table-body')).toContainText(name);

    const deleteRes = await page.request.delete(`/api/contacts/${created.id}`);
    await expectOk(deleteRes, 'DELETE /api/contacts', 204);

    // Re-run the filter so the table reloads from the server.
    await page.fill('#contact-filter', '');
    await page.fill('#contact-filter', name);
    await expect(page.locator('#contact-table-body tr', { hasText: name })).toHaveCount(0);
  });
});
