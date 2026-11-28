import { test, expect } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123';

async function signIn(page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

test.describe('contacts', () => {
  test('creating a contact from the form adds it to the contacts table', async ({ page }) => {
    await signIn(page);

    await page.click('#nav-contacts');
    await expect(page.locator('#view-contacts')).toBeVisible();

    await page.click('#contact-new');
    await expect(page.locator('#contact-form')).toBeVisible();

    const name = `E2E Contact ${Date.now()}`;
    await page.fill('#contact-name-input', name);
    await page.fill('#contact-email', `e2e+${Date.now()}@example.com`);
    await page.click('#contact-save');

    await expect(page.locator('#contact-table-body')).toContainText(name);
  });

  test('cancelling the contact form hides it without saving', async ({ page }) => {
    await signIn(page);

    await page.click('#nav-contacts');
    await page.click('#contact-new');
    await expect(page.locator('#contact-form')).toBeVisible();

    await page.fill('#contact-name-input', 'Cancelled Contact');
    await page.click('#contact-cancel');

    await expect(page.locator('#contact-form')).toBeHidden();
    await expect(page.locator('#contact-table-body')).not.toContainText('Cancelled Contact');
  });
});