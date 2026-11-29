# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: navigation.spec.ts >> navigation >> clicking nav items switches the visible section
- Location: e2e/navigation.spec.ts:4:7

# Error details

```
Error: expect(locator).toHaveClass(expected) failed

Locator: locator('#section-dashboard')
Expected pattern: /active/
Timeout: 5000ms
Error: element(s) not found

Call log:
  - Expect "toHaveClass" with timeout 5000ms
  - waiting for locator('#section-dashboard')

```

```yaml
- heading "Sign in to Accountable CRM" [level=1]
- text: Email
- textbox "Email"
- text: Password
- textbox "Password"
- button "Sign in"
- alert
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | test.describe('navigation', () => {
  4  |   test('clicking nav items switches the visible section', async ({ page }) => {
  5  |     await page.goto('/');
> 6  |     await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
     |                                                      ^ Error: expect(locator).toHaveClass(expected) failed
  7  | 
  8  |     await page.click('#nav-organizations');
  9  |     await expect(page.locator('#section-organizations')).toHaveClass(/active/);
  10 |     await expect(page.locator('#section-dashboard')).not.toHaveClass(/active/);
  11 |     await expect(page.locator('#nav-organizations')).toHaveClass(/active/);
  12 | 
  13 |     await page.click('#nav-contacts');
  14 |     await expect(page.locator('#section-contacts')).toHaveClass(/active/);
  15 |     await expect(page.locator('#section-organizations')).not.toHaveClass(/active/);
  16 | 
  17 |     await page.click('#nav-deals');
  18 |     await expect(page.locator('#section-deals')).toHaveClass(/active/);
  19 | 
  20 |     await page.click('#nav-pipeline');
  21 |     await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
  22 |     await expect(page.locator('#nav-pipeline')).toHaveClass(/active/);
  23 | 
  24 |     await page.click('#nav-dashboard');
  25 |     await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
  26 |     await expect(page.locator('#section-pipeline')).not.toHaveClass(/active/);
  27 |   });
  28 | });
```