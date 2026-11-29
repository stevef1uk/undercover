# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: deals.spec.ts >> deals >> deal value is formatted as currency in the deals table
- Location: e2e/deals.spec.ts:43:7

# Error details

```
Error: expect(locator).toContainText(expected) failed

Locator: locator('#deal-table-body tr').filter({ hasText: 'E2E Currency Deal 1795942188744' })
Expected substring: "$1,234.50"
Received string:    "E2E Currency Deal 1795942188744New$0.00Delete"
Timeout: 5000ms

Call log:
  - Expect "toContainText" with timeout 5000ms
  - waiting for locator('#deal-table-body tr').filter({ hasText: 'E2E Currency Deal 1795942188744' })
    14 × locator resolved to <tr>…</tr>
       - unexpected value "E2E Currency Deal 1795942188744New$0.00Delete"

```

```yaml
- row "E2E Currency Deal 1795942188744 New $0.00 Delete":
  - cell "E2E Currency Deal 1795942188744"
  - cell "New"
  - cell "$0.00"
  - cell
  - cell
  - cell
  - cell "Delete":
    - button "Delete"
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
  15  | async function openDeals(page: Page) {
  16  |   await page.click('#nav-deals');
  17  |   await expect(page.locator('#section-deals')).toHaveClass(/active/);
  18  |   await expect(page.locator('#view-deals')).toBeVisible();
  19  | }
  20  | 
  21  | test.describe('deals', () => {
  22  |   // The current UI has no "add deal" form (only org/stage selects), so creation
  23  |   // is seeded through the API and the form path is deferred.
  24  |   test.fixme('creating a deal via the form adds it to the deals table', async () => {
  25  |     // Blocked: index.html has no deal title/value/submit controls yet.
  26  |   });
  27  | 
  28  |   test('a deal created through the API is listed in the deals table', async ({ page }) => {
  29  |     await signIn(page);
  30  |     const stamp = Date.now();
  31  |     const name = `E2E Deal ${stamp}`;
  32  | 
  33  |     const createRes = await page.request.post('/api/deals', {
  34  |       data: { name, stage: 'New', value_cents: 150000 },
  35  |     });
  36  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  37  | 
  38  |     await openDeals(page);
  39  |     await page.fill('#deal-filter', name);
  40  |     await expect(page.locator('#deal-table-body')).toContainText(name);
  41  |   });
  42  | 
  43  |   test('deal value is formatted as currency in the deals table', async ({ page }) => {
  44  |     await signIn(page);
  45  |     const stamp = Date.now();
  46  |     const name = `E2E Currency Deal ${stamp}`;
  47  | 
  48  |     const createRes = await page.request.post('/api/deals', {
  49  |       data: { name, stage: 'New', value_cents: 123450 },
  50  |     });
  51  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  52  | 
  53  |     await openDeals(page);
  54  |     await page.fill('#deal-filter', name);
  55  |     const row = page.locator('#deal-table-body tr', { hasText: name });
> 56  |     await expect(row).toContainText('$1,234.50');
      |                       ^ Error: expect(locator).toContainText(expected) failed
  57  |   });
  58  | 
  59  |   // The UI does not yet mark late open deals with a highlight class.
  60  |   test.fixme('a late open deal is visually distinct in the deals table', async () => {
  61  |     // Blocked: no late/overdue highlight class is rendered by app.js for deal rows.
  62  |   });
  63  | 
  64  |   test('editing a deal via the API updates its stage and is reflected in the deals table', async ({ page }) => {
  65  |     await signIn(page);
  66  |     const stamp = Date.now();
  67  |     const name = `E2E Edit Deal ${stamp}`;
  68  | 
  69  |     const createRes = await page.request.post('/api/deals', {
  70  |       data: { name, stage: 'New', value_cents: 10000 },
  71  |     });
  72  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  73  |     const created = await createRes.json();
  74  | 
  75  |     const updateRes = await page.request.put(`/api/deals/${created.id}`, {
  76  |       data: { name, stage: 'Won', value_cents: 10000 },
  77  |     });
  78  |     expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBeLessThan(300);
  79  | 
  80  |     await openDeals(page);
  81  |     await page.fill('#deal-filter', name);
  82  |     await expect(page.locator('#deal-table-body tr', { hasText: name })).toContainText('Won');
  83  |   });
  84  | 
  85  |   test('deleting a deal removes it from the deals table', async ({ page }) => {
  86  |     await signIn(page);
  87  |     const stamp = Date.now();
  88  |     const name = `E2E Delete Deal ${stamp}`;
  89  | 
  90  |     const createRes = await page.request.post('/api/deals', {
  91  |       data: { name, stage: 'New', value_cents: 5000 },
  92  |     });
  93  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  94  |     const created = await createRes.json();
  95  | 
  96  |     await openDeals(page);
  97  |     await page.fill('#deal-filter', name);
  98  |     const row = page.locator('#deal-table-body tr', { hasText: name });
  99  |     await expect(row).toBeVisible();
  100 | 
  101 |     await row.locator(`button.deal-delete[data-id="${created.id}"]`).click();
  102 |     await expect(page.locator('#deal-table-body')).not.toContainText(name);
  103 |   });
  104 | });
  105 | 
```