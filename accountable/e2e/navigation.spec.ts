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

test.describe('navigation', () => {
  test('clicking nav items switches the visible section', async ({ page }) => {
    await signIn(page);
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
