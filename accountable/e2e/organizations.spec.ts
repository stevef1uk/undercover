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
});