# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: navigation.spec.ts >> navigation >> clicking nav items switches the visible section
- Location: e2e/navigation.spec.ts:4:7

# Error details

```
Test timeout of 10000ms exceeded.
```

```
Error: page.click: Test timeout of 10000ms exceeded.
Call log:
  - waiting for locator('#nav-organizations')
    - locator resolved to <button type="button" class="nav-link" id="nav-organizations" data-view="organizations">Organizations</button>
  - attempting click action
    2 × waiting for element to be visible, enabled and stable
      - element is not visible
    - retrying click action
    - waiting 20ms
    2 × waiting for element to be visible, enabled and stable
      - element is not visible
    - retrying click action
      - waiting 100ms
    19 × waiting for element to be visible, enabled and stable
       - element is not visible
     - retrying click action
       - waiting 500ms

```

# Page snapshot

```yaml
- generic [ref=e3]:
  - heading "Sign in to Accountable CRM" [level=1] [ref=e4]
  - text: Email
  - textbox "Email" [ref=e5]
  - text: Password
  - textbox "Password" [ref=e6]
  - button "Sign in" [ref=e7]
  - alert
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | test.describe('navigation', () => {
  4  |   test('clicking nav items switches the visible section', async ({ page }) => {
  5  |     await page.goto('/');
  6  |     await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
  7  | 
> 8  |     await page.click('#nav-organizations');
     |                ^ Error: page.click: Test timeout of 10000ms exceeded.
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