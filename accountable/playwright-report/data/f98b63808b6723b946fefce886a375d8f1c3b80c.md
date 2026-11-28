# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: dashboard.spec.ts >> dashboard >> creating a deal increases the open deal count and open deal value
- Location: e2e/dashboard.spec.ts:36:7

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
- heading "Sign in to CRM" [level=1]
- text: Email
- textbox "Email"
- text: Password
- textbox "Password"
- alert
- button "Sign in"
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | test.describe('dashboard', () => {
  4  |   test('dashboard organization count matches the organizations API', async ({ page, request }) => {
  5  |     const stamp = Date.now();
  6  | 
  7  |     // Seed an organization so the dashboard has at least one real record to count.
  8  |     const orgRes = await request.post('/api/organizations', { data: { name: `E2E Dash Org ${stamp}` } });
  9  |     expect(orgRes.status()).toBe(201);
  10 | 
  11 |     // Other specs run in parallel and may add organizations. The dashboard only
  12 |     // loads data on page load, so reload each poll attempt and compare the
  13 |     // freshly rendered count with the count the API reports at that moment.
  14 |     await expect.poll(async () => {
  15 |       await page.goto('/');
  16 |       await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
  17 |       const listRes = await request.get('/api/organizations');
  18 |       const orgs = await listRes.json();
  19 |       const expected = String(Array.isArray(orgs) ? orgs.length : -1);
  20 |       await expect(page.locator('#summary-organizations-count')).not.toHaveText('0', { timeout: 1000 }).catch(() => {});
  21 |       const shown = (await page.textContent('#summary-organizations-count')) || '';
  22 |       return shown.trim() === expected;
  23 |     }, { timeout: 15000, intervals: [250, 500, 1000] }).toBe(true);
  24 |   });
  25 | 
  26 |   test('dashboard summary cards render numeric values', async ({ page }) => {
  27 |     await page.goto('/');
  28 |     await expect(page.locator('#dashboard-summary')).toBeVisible();
  29 | 
  30 |     for (const id of ['#summary-organizations-count', '#summary-contacts-count', '#summary-deals-open-count']) {
  31 |       await expect(page.locator(id)).toHaveText(/^\d+$/);
  32 |     }
  33 |     await expect(page.locator('#summary-deals-value')).toHaveText(/^[\d,]+\.\d{2}$/);
  34 |   });
  35 | 
  36 |   test('creating a deal increases the open deal count and open deal value', async ({ page, request }) => {
  37 |     const stamp = Date.now();
  38 |     const parseMoney = (text: string | null) => Number((text || '0').replace(/,/g, '').trim());
  39 | 
  40 |     await page.goto('/');
> 41 |     await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
     |                                                      ^ Error: expect(locator).toHaveClass(expected) failed
  42 |     const beforeCount = Number(((await page.textContent('#summary-deals-open-count')) || '0').trim());
  43 |     const beforeValue = parseMoney(await page.textContent('#summary-deals-value'));
  44 | 
  45 |     const createRes = await request.post('/api/deals', {
  46 |       data: { name: `E2E Dash Deal ${stamp}`, stage: 'New', value_cents: 123400 },
  47 |     });
  48 |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  49 | 
  50 |     // Other specs run in parallel, so require at least the increase from this deal.
  51 |     await expect.poll(async () => {
  52 |       await page.goto('/');
  53 |       return Number(((await page.textContent('#summary-deals-open-count')) || '0').trim());
  54 |     }, { timeout: 15000, intervals: [250, 500, 1000] }).toBeGreaterThan(beforeCount);
  55 | 
  56 |     await expect.poll(async () => {
  57 |       await page.goto('/');
  58 |       return parseMoney(await page.textContent('#summary-deals-value'));
  59 |     }, { timeout: 15000, intervals: [250, 500, 1000] }).toBeGreaterThanOrEqual(beforeValue + 1234);
  60 |   });
  61 | 
  62 |   test('a follow-up activity appears in the Dashboard follow-ups list', async ({ page, request }) => {
  63 |     const stamp = Date.now();
  64 |     const description = `E2E Dash Follow-up ${stamp}`;
  65 | 
  66 |     const createRes = await request.post('/api/activities', {
  67 |       data: {
  68 |         type: 'call',
  69 |         description,
  70 |         happened_at: new Date().toISOString(),
  71 |         follow_up: '2030-02-01',
  72 |       },
  73 |     });
  74 |     expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
  75 | 
  76 |     await page.goto('/');
  77 |     await expect(page.locator('#dashboard-followups-list')).toContainText(description);
  78 |     await expect(page.locator('#dashboard-followups-empty')).toHaveClass(/hidden/);
  79 |   });
  80 | });
```