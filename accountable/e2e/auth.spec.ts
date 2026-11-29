import { test, expect } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123'; // allow-secret: demo teammate seed password defined in SPEC.md/backend.md (test fixture, not a real credential)

test.describe('auth', () => {
  test('signing in with valid credentials shows the app shell', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('#login-view')).toBeVisible();

    await page.fill('#login-email', EMAIL);
    await page.fill('#login-password', PASSWORD);
    await page.click('#login-submit');

    await expect(page.locator('#app-shell')).toBeVisible();
    await expect(page.locator('#login-view')).toBeHidden();
  });

  test('signing in with a wrong password shows an error and stays on login', async ({ page }) => {
    await page.goto('/');
    await page.fill('#login-email', EMAIL);
    await page.fill('#login-password', 'not-the-password');
    await page.click('#login-submit');

    await expect(page.locator('#login-error')).not.toHaveText('');
    await expect(page.locator('#login-view')).toBeVisible();
    await expect(page.locator('#app-shell')).toBeHidden();
  });

  test('signing out returns to the login view', async ({ page }) => {
    await page.goto('/');
    await page.fill('#login-email', EMAIL);
    await page.fill('#login-password', PASSWORD);
    await page.click('#login-submit');
    await expect(page.locator('#app-shell')).toBeVisible();

    await page.click('#user-menu-button');
    await page.click('#signout-button');

    await expect(page.locator('#login-view')).toBeVisible();
    await expect(page.locator('#app-shell')).toBeHidden();
  });
});