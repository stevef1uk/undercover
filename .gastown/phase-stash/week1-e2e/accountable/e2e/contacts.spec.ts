import { test, expect } from '@playwright/test';

test.describe('contacts', () => {
  test('creating a contact via the form adds it to the contacts table', async ({ page, request }) => {
    const stamp = Date.now();
    const orgName = `E2E Org ${stamp}`;
    const name = `E2E Contact ${stamp}`;

    // Seed an organization so the contact form has a real organization to link.
    const orgRes = await request.post('/api/organizations', { data: { name: orgName } });
    expect(orgRes.status()).toBe(201);

    await page.goto('/');
    await page.click('#nav-contacts');
    await expect(page.locator('#section-contacts')).toHaveClass(/active/);

    // Wait for the organization select to be populated with a real option.
    await page.waitForFunction(() => {
      const sel = document.getElementById('contact-organization-id') as HTMLSelectElement | null;
      return !!sel && Array.from(sel.options).some((o) => o.value !== '');
    });
    await page.selectOption('#contact-organization-id', { index: 1 });

    await page.fill('#contact-name', name);
    await page.fill('#contact-email', `e2e-${stamp}@example.com`);

    // Wait for the POST to complete so a server-side rejection is reported directly.
    const [createRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith('/api/contacts') && r.request().method() === 'POST'),
      page.click('#contact-submit'),
    ]);
    expect(createRes.status(), `POST /api/contacts body: ${await createRes.text()}`).toBe(201);

    await expect(page.locator('#contact-error')).toHaveText('');
    await expect(page.locator('#contacts-tbody')).toContainText(name);
    await expect(page.locator('#contacts-empty')).toHaveClass(/hidden/);
  });

  test('editing a contact in the table updates its row', async ({ page, request }) => {
    const stamp = Date.now();
    const name = `E2E Edit Contact ${stamp}`;
    const renamed = `E2E Renamed Contact ${stamp}`;

    const seedRes = await request.post('/api/contacts', {
      data: { name, email: `edit-${stamp}@example.com`, status: 'lead' },
    });
    expect(seedRes.status(), `POST /api/contacts body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    await page.goto('/');
    await page.click('#nav-contacts');
    await expect(page.locator('#section-contacts')).toHaveClass(/active/);

    const row = page.locator('#contacts-tbody tr', { hasText: name });
    await expect(row).toHaveCount(1);
    await row.getByRole('button', { name: 'Edit' }).click();

    await expect(page.locator('#contact-id')).toHaveValue(String(seeded.id));
    await page.fill('#contact-name', renamed);

    const [updateRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(`/api/contacts/${seeded.id}`) && r.request().method() === 'PUT'),
      page.click('#contact-submit'),
    ]);
    expect(updateRes.status(), `PUT /api/contacts body: ${await updateRes.text()}`).toBe(200);

    await expect(page.locator('#contacts-tbody')).toContainText(renamed);
    await expect(page.locator('#contacts-tbody')).not.toContainText(name);
  });

  test('deleting a contact removes it from the contacts table', async ({ page, request }) => {
    const stamp = Date.now();
    const name = `E2E Delete Contact ${stamp}`;

    const seedRes = await request.post('/api/contacts', {
      data: { name, email: `delete-${stamp}@example.com`, status: 'lead' },
    });
    expect(seedRes.status(), `POST /api/contacts body: ${await seedRes.text()}`).toBe(201);
    const seeded = await seedRes.json();

    await page.goto('/');
    await page.click('#nav-contacts');
    await expect(page.locator('#section-contacts')).toHaveClass(/active/);

    const row = page.locator('#contacts-tbody tr', { hasText: name });
    await expect(row).toHaveCount(1);

    const [deleteRes] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(`/api/contacts/${seeded.id}`) && r.request().method() === 'DELETE'),
      row.getByRole('button', { name: 'Delete' }).click(),
    ]);
    expect(deleteRes.status(), `DELETE /api/contacts body: ${await deleteRes.text()}`).toBe(204);

    await expect(page.locator('#contacts-tbody')).not.toContainText(name);
  });
});