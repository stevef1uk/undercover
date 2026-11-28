import { test, expect } from '@playwright/test';

test.describe('navigation', () => {
  test('clicking nav items switches the visible section', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('#section-dashboard')).toHaveClass(/active/);

    await page.click('#nav-organizations');
    await expect(page.locator('#section-organizations')).toHaveClass(/active/);
    await expect(page.locator('#section-dashboard')).not.toHaveClass(/active/);
    await expect(page.locator('#nav-organizations')).toHaveClass(/active/);

    await page.click('#nav-contacts');
    await expect(page.locator('#section-contacts')).toHaveClass(/active/);
    await expect(page.locator('#section-organizations')).not.toHaveClass(/active/);

    await page.click('#nav-deals');
    await expect(page.locator('#section-deals')).toHaveClass(/active/);

    await page.click('#nav-pipeline');
    await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
    await expect(page.locator('#nav-pipeline')).toHaveClass(/active/);

    await page.click('#nav-dashboard');
    await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
    await expect(page.locator('#section-pipeline')).not.toHaveClass(/active/);
  });
});