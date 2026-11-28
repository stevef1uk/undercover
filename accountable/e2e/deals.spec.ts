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
});