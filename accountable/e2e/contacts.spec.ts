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
});