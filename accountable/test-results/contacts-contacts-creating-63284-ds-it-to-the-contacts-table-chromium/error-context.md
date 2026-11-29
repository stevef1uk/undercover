# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: contacts.spec.ts >> contacts >> creating a contact from the form adds it to the contacts table
- Location: e2e/contacts.spec.ts:16:7

# Error details

```
Error: expect(locator).toBeVisible() failed

Locator:  locator('#view-contacts')
Expected: visible
Received: hidden
Timeout:  5000ms

Call log:
  - Expect "toBeVisible" with timeout 5000ms
  - waiting for locator('#view-contacts')
    14 × locator resolved to <section id="view-contacts" class="view app-section">…</section>
       - unexpected value "hidden"

```

```yaml
- banner:
  - heading "Accountable CRM" [level=1]
  - navigation:
    - button "Dashboard"
    - button "Organizations"
    - button "Contacts"
    - button "Deals"
    - button "Pipeline"
  - searchbox "Search"
  - button "AR"
- main
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | // Demo teammate seeded by cmd/server/main.go seedTeammates.
  4  | const EMAIL = 'alex@accountable.local';
  5  | const PASSWORD = 'password123';
  6  | 
  7  | async function signIn(page) {
  8  |   await page.goto('/');
  9  |   await page.fill('#login-email', EMAIL);
  10 |   await page.fill('#login-password', PASSWORD);
  11 |   await page.click('#login-submit');
  12 |   await expect(page.locator('#app-shell')).toBeVisible();
  13 | }
  14 | 
  15 | test.describe('contacts', () => {
  16 |   test('creating a contact from the form adds it to the contacts table', async ({ page }) => {
  17 |     await signIn(page);
  18 | 
  19 |     await page.click('#nav-contacts');
> 20 |     await expect(page.locator('#view-contacts')).toBeVisible();
     |                                                  ^ Error: expect(locator).toBeVisible() failed
  21 | 
  22 |     await page.click('#contact-new');
  23 |     await expect(page.locator('#contact-form')).toBeVisible();
  24 | 
  25 |     const name = `E2E Contact ${Date.now()}`;
  26 |     await page.fill('#contact-name-input', name);
  27 |     await page.fill('#contact-email', `e2e+${Date.now()}@example.com`);
  28 |     await page.click('#contact-save');
  29 | 
  30 |     await expect(page.locator('#contact-table-body')).toContainText(name);
  31 |   });
  32 | 
  33 |   test('cancelling the contact form hides it without saving', async ({ page }) => {
  34 |     await signIn(page);
  35 | 
  36 |     await page.click('#nav-contacts');
  37 |     await page.click('#contact-new');
  38 |     await expect(page.locator('#contact-form')).toBeVisible();
  39 | 
  40 |     await page.fill('#contact-name-input', 'Cancelled Contact');
  41 |     await page.click('#contact-cancel');
  42 | 
  43 |     await expect(page.locator('#contact-form')).toBeHidden();
  44 |     await expect(page.locator('#contact-table-body')).not.toContainText('Cancelled Contact');
  45 |   });
  46 | });
```