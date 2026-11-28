# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: deals.spec.ts >> deals >> creating a deal via the form adds it to the deals table
- Location: e2e/deals.spec.ts:4:7

# Error details

```
Test timeout of 10000ms exceeded.
```

```
Error: page.click: Test timeout of 10000ms exceeded.
Call log:
  - waiting for locator('#nav-deals')
    - locator resolved to <button type="button" id="nav-deals" class="nav-link" data-view="deals">Deals</button>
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
  - heading "Sign in to CRM" [level=1] [ref=e4]
  - generic [ref=e5]: Email
  - textbox "Email" [ref=e6]
  - generic [ref=e7]: Password
  - textbox "Password" [ref=e8]
  - alert
  - button "Sign in" [ref=e9] [cursor=pointer]
```

# Test source

```ts
  1   | import { test, expect } from '@playwright/test';
  2   | 
  3   | test.describe('deals', () => {
  4   |   test('creating a deal via the form adds it to the deals table', async ({ page }) => {
  5   |     const stamp = Date.now();
  6   |     const title = `E2E Deal ${stamp}`;
  7   | 
  8   |     await page.goto('/');
> 9   |     await page.click('#nav-deals');
      |                ^ Error: page.click: Test timeout of 10000ms exceeded.
  10  |     await expect(page.locator('#section-deals')).toHaveClass(/active/);
  11  | 
  12  |     await page.fill('#deal-title', title);
  13  |     await page.fill('#deal-value', '1500');
  14  |     await page.selectOption('#deal-stage', 'prospecting');
  15  | 
  16  |     // Wait for the POST so a server-side rejection is reported with its body.
  17  |     const [createRes] = await Promise.all([
  18  |       page.waitForResponse((r) => r.url().endsWith('/api/deals') && r.request().method() === 'POST'),
  19  |       page.click('#deal-submit'),
  20  |     ]);
  21  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  22  | 
  23  |     await expect(page.locator('#deal-error')).toHaveText('');
  24  |     await expect(page.locator('#deals-tbody')).toContainText(title);
  25  |     await expect(page.locator('#deals-empty')).toHaveClass(/hidden/);
  26  |   });
  27  | 
  28  |   test('deal value is formatted as currency in the deals table', async ({ page, request }) => {
  29  |     const stamp = Date.now();
  30  |     const title = `E2E Currency Deal ${stamp}`;
  31  | 
  32  |     const createRes = await request.post('/api/deals', {
  33  |       data: { name: title, stage: 'New', value_cents: 123450 },
  34  |     });
  35  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  36  | 
  37  |     await page.goto('/');
  38  |     await page.click('#nav-deals');
  39  |     await expect(page.locator('#section-deals')).toHaveClass(/active/);
  40  | 
  41  |     const row = page.locator('#deals-tbody tr', { hasText: title });
  42  |     await expect(row).toHaveCount(1);
  43  |     await expect(row.locator('td').nth(3)).toHaveText(/^[\d,]+\.\d{2}$/);
  44  |     await expect(row.locator('td').nth(3)).toHaveText('1,234.50');
  45  |   });
  46  | 
  47  |   test('a late open deal is visually distinct in the deals table', async ({ page, request }) => {
  48  |     const stamp = Date.now();
  49  |     const title = `E2E Late Deal ${stamp}`;
  50  | 
  51  |     const createRes = await request.post('/api/deals', {
  52  |       data: { name: title, stage: 'Qualified', value_cents: 50000, close_date: '2020-01-01' },
  53  |     });
  54  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  55  | 
  56  |     await page.goto('/');
  57  |     await page.click('#nav-deals');
  58  |     await expect(page.locator('#section-deals')).toHaveClass(/active/);
  59  | 
  60  |     const row = page.locator('#deals-tbody tr', { hasText: title });
  61  |     await expect(row).toHaveCount(1);
  62  |     await expect(row).toHaveClass(/late/);
  63  |   });
  64  | 
  65  |   test('editing a deal via the API updates its stage and is reflected in the deals table', async ({ page, request }) => {
  66  |     const stamp = Date.now();
  67  |     const title = `E2E Edit Deal ${stamp}`;
  68  | 
  69  |     const createRes = await request.post('/api/deals', {
  70  |       data: { name: title, stage: 'New', value_cents: 10000 },
  71  |     });
  72  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  73  |     const created = await createRes.json();
  74  | 
  75  |     const updateRes = await request.put(`/api/deals/${created.id}`, {
  76  |       data: { name: title, stage: 'Won', value_cents: 20000 },
  77  |     });
  78  |     expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBe(200);
  79  | 
  80  |     const listRes = await request.get('/api/deals');
  81  |     const deals = await listRes.json();
  82  |     const found = deals.find((d: { id: number }) => d.id === created.id);
  83  |     expect(found).toBeDefined();
  84  |     expect(found.stage).toBe('Won');
  85  |     expect(found.value_cents).toBe(20000);
  86  | 
  87  |     await page.goto('/');
  88  |     await page.click('#nav-deals');
  89  |     await expect(page.locator('#deals-tbody')).toContainText(title);
  90  |   });
  91  | 
  92  |   test('deleting a deal removes it from the deals table', async ({ page, request }) => {
  93  |     const stamp = Date.now();
  94  |     const title = `E2E Delete Deal ${stamp}`;
  95  | 
  96  |     const createRes = await request.post('/api/deals', {
  97  |       data: { name: title, stage: 'New', value_cents: 5000 },
  98  |     });
  99  |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  100 |     const created = await createRes.json();
  101 | 
  102 |     await page.goto('/');
  103 |     await page.click('#nav-deals');
  104 |     await expect(page.locator('#section-deals')).toHaveClass(/active/);
  105 | 
  106 |     const row = page.locator('#deals-tbody tr', { hasText: title });
  107 |     await expect(row).toHaveCount(1);
  108 | 
  109 |     const [deleteRes] = await Promise.all([
```