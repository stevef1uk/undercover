# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: dashboard.spec.ts >> dashboard >> navigating to the dashboard shows the KPI numbers
- Location: e2e/dashboard.spec.ts:16:7

# Error details

```
Error: expect(locator).toBeVisible() failed

Locator:  locator('#view-organizations')
Expected: visible
Received: hidden
Timeout:  5000ms

Call log:
  - Expect "toBeVisible" with timeout 5000ms
  - waiting for locator('#view-organizations')
    14 × locator resolved to <section id="view-organizations" class="view app-section">…</section>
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
  15 | test.describe('dashboard', () => {
  16 |   test('navigating to the dashboard shows the KPI numbers', async ({ page }) => {
  17 |     await signIn(page);
  18 | 
  19 |     // Leave the dashboard and come back through the real nav control.
  20 |     await page.click('#nav-organizations');
> 21 |     await expect(page.locator('#view-organizations')).toBeVisible();
     |                                                       ^ Error: expect(locator).toBeVisible() failed
  22 | 
  23 |     await page.click('#nav-dashboard');
  24 |     await expect(page.locator('#view-dashboard')).toBeVisible();
  25 | 
  26 |     for (const id of [
  27 |       '#dash-expected-revenue',
  28 |       '#dash-won-month',
  29 |       '#dash-open-value',
  30 |       '#dash-open-count',
  31 |     ]) {
  32 |       await expect(page.locator(id)).toBeVisible();
  33 |       // Every KPI is rendered with content (currency or count), never left blank.
  34 |       await expect(page.locator(id)).not.toHaveText('');
  35 |     }
  36 | 
  37 |     // The stage chart and totals containers are rendered by app.js; the chart
  38 |     // may have no visible bars for empty stages, so assert presence in the DOM.
  39 |     await expect(page.locator('#dash-stage-chart')).toBeAttached();
  40 |     await expect(page.locator('#dash-stage-totals')).toBeAttached();
  41 |   });
  42 | 
  43 |   test('dashboard currency KPIs are formatted as USD', async ({ page }) => {
  44 |     await signIn(page);
  45 | 
  46 |     await page.click('#nav-dashboard');
  47 |     await expect(page.locator('#view-dashboard')).toBeVisible();
  48 | 
  49 |     // money() in app.js renders cents as "$<number>".
  50 |     await expect(page.locator('#dash-open-value')).toHaveText(/^\$[\d,]+$/);
  51 |     await expect(page.locator('#dash-expected-revenue')).toHaveText(/^\$[\d,]+$/);
  52 |     await expect(page.locator('#dash-won-month')).toHaveText(/^\$[\d,]+$/);
  53 |   });
  54 | });
```