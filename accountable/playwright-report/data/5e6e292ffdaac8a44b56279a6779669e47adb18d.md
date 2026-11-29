# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: dashboard.spec.ts >> dashboard >> creating an open deal changes the open pipeline KPIs on the dashboard
- Location: e2e/dashboard.spec.ts:64:7

# Error details

```
Error: expect(received).toBe(expected) // Object.is equality

Expected: 14861950
Received: 15140400

Call Log:
- Timeout 5000ms exceeded while waiting on the predicate
```

# Page snapshot

```yaml
- generic [ref=e2]:
  - banner [ref=e3]:
    - heading "Accountable CRM" [level=1] [ref=e4]
    - navigation [ref=e5]:
      - button "Dashboard" [active] [ref=e6] [cursor=pointer]
      - button "Organizations" [ref=e7] [cursor=pointer]
      - button "Contacts" [ref=e8] [cursor=pointer]
      - button "Deals" [ref=e9] [cursor=pointer]
      - button "Pipeline" [ref=e10] [cursor=pointer]
    - generic [ref=e11]:
      - searchbox "Search" [ref=e13]
      - button "AR" [ref=e15] [cursor=pointer]
  - main [ref=e16]:
    - generic [ref=e18]:
      - heading "Dashboard" [level=2] [ref=e19]
      - generic [ref=e20]:
        - generic [ref=e21]: "Expected revenue: $151,404.00"
        - generic [ref=e22]: "Won this month: $2,300.00"
        - generic [ref=e23]: "Open pipeline: $151,404.00"
        - generic [ref=e24]: "Open deals: 212"
      - heading "Stage totals" [level=3] [ref=e25]
      - list [ref=e26]:
        - listitem [ref=e27]: "Won: $2,300.00"
        - listitem [ref=e28]: "New: $138,204.00"
        - listitem [ref=e29]: "Proposal: $13,200.00"
      - heading "Overdue follow-ups" [level=3] [ref=e30]
      - list
      - heading "Upcoming follow-ups" [level=3] [ref=e31]
      - list
```

# Test source

```ts
  1   | import { test, expect, Page } from '@playwright/test';
  2   | 
  3   | // Demo teammate seeded by cmd/server/main.go seedTeammates.
  4   | const EMAIL = 'alex@accountable.local';
  5   | const PASSWORD = 'password123';
  6   | 
  7   | async function signIn(page: Page) {
  8   |   await page.goto('/');
  9   |   await page.fill('#login-email', EMAIL);
  10  |   await page.fill('#login-password', PASSWORD);
  11  |   await page.click('#login-submit');
  12  |   await expect(page.locator('#app-shell')).toBeVisible();
  13  | }
  14  | 
  15  | // Parses "$1,234.56" into cents.
  16  | async function readCents(page: Page, id: string): Promise<number> {
  17  |   const text = (await page.locator(id).textContent()) ?? '';
  18  |   return Math.round(Number(text.replace(/[$,]/g, '')) * 100);
  19  | }
  20  | 
  21  | async function readCount(page: Page, id: string): Promise<number> {
  22  |   const text = (await page.locator(id).textContent()) ?? '';
  23  |   return parseInt(text.replace(/,/g, ''), 10);
  24  | }
  25  | 
  26  | test.describe('dashboard', () => {
  27  |   test('navigating to the dashboard shows the KPI numbers', async ({ page }) => {
  28  |     await signIn(page);
  29  | 
  30  |     // Leave the dashboard and come back through the real nav control.
  31  |     await page.click('#nav-organizations');
  32  |     await expect(page.locator('#view-organizations')).toBeVisible();
  33  | 
  34  |     await page.click('#nav-dashboard');
  35  |     await expect(page.locator('#view-dashboard')).toBeVisible();
  36  | 
  37  |     for (const id of [
  38  |       '#dash-expected-revenue',
  39  |       '#dash-won-month',
  40  |       '#dash-open-value',
  41  |       '#dash-open-count',
  42  |     ]) {
  43  |       await expect(page.locator(id)).toBeVisible();
  44  |       // Every KPI is rendered with content (currency or count), never left blank.
  45  |       await expect(page.locator(id)).not.toHaveText('');
  46  |     }
  47  | 
  48  |     // The stage totals container is rendered by app.js; assert presence in the DOM.
  49  |     await expect(page.locator('#dash-stage-totals')).toBeAttached();
  50  |   });
  51  | 
  52  |   test('dashboard currency KPIs are formatted as USD', async ({ page }) => {
  53  |     await signIn(page);
  54  | 
  55  |     await page.click('#nav-dashboard');
  56  |     await expect(page.locator('#view-dashboard')).toBeVisible();
  57  | 
  58  |     // money() in app.js renders cents as "$<number>".
  59  |     await expect(page.locator('#dash-open-value')).toHaveText(/^\$[\d,]+\.\d{2}$/);
  60  |     await expect(page.locator('#dash-expected-revenue')).toHaveText(/^\$[\d,]+\.\d{2}$/);
  61  |     await expect(page.locator('#dash-won-month')).toHaveText(/^\$[\d,]+\.\d{2}$/);
  62  |   });
  63  | 
  64  |   test('creating an open deal changes the open pipeline KPIs on the dashboard', async ({ page }) => {
  65  |     await signIn(page);
  66  | 
  67  |     // Only collect errors from the authenticated dashboard flow. The app
  68  |     // probes /api/auth/me before sign-in, which is an expected 401.
  69  |     const errors: string[] = [];
  70  |     page.on('pageerror', (e) => errors.push(e.message));
  71  |     page.on('console', (m) => {
  72  |       if (m.type() === 'error') errors.push(m.text());
  73  |     });
  74  | 
  75  |     await page.click('#nav-dashboard');
  76  |     await expect(page.locator('#view-dashboard')).toBeVisible();
  77  | 
  78  |     const beforeValue = await readCents(page, '#dash-open-value');
  79  |     const beforeCount = await readCount(page, '#dash-open-count');
  80  | 
  81  |     // Create an open deal for the signed-in session (same browser context, so the
  82  |     // session cookie authenticates the request).
  83  |     const stamp = Date.now();
  84  |     const dealAmount = 123450; // cents
  85  |     const createRes = await page.request.post('/api/deals', {
  86  |       data: { name: `E2E Dashboard Deal ${stamp}`, stage: 'New', value_cents: dealAmount },
  87  |     });
  88  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  89  | 
  90  |     // Re-enter the dashboard through the real nav control so KPIs reload.
  91  |     await page.click('#nav-organizations');
  92  |     await expect(page.locator('#view-organizations')).toBeVisible();
  93  |     await page.click('#nav-dashboard');
  94  |     await expect(page.locator('#view-dashboard')).toBeVisible();
  95  | 
  96  |     await expect.poll(() => readCount(page, '#dash-open-count')).toBe(beforeCount + 1);
> 97  |     await expect.poll(() => readCents(page, '#dash-open-value')).toBe(beforeValue + dealAmount);
      |                                                                  ^ Error: expect(received).toBe(expected) // Object.is equality
  98  | 
  99  |     expect(errors, `console/page errors: ${errors.join('; ')}`).toEqual([]);
  100 |   });
  101 | });
```