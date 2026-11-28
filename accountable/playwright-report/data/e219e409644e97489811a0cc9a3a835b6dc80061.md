# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: pipeline.spec.ts >> pipeline >> pipeline section shows six stage columns
- Location: e2e/pipeline.spec.ts:13:7

# Error details

```
Test timeout of 10000ms exceeded.
```

```
Error: page.click: Test timeout of 10000ms exceeded.
Call log:
  - waiting for locator('#nav-pipeline')
    - locator resolved to <button type="button" class="nav-link" id="nav-pipeline" data-view="pipeline">Pipeline</button>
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
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | const STAGE_COLUMNS = [
  4  |   '#pipeline-prospecting',
  5  |   '#pipeline-qualification',
  6  |   '#pipeline-proposal',
  7  |   '#pipeline-negotiation',
  8  |   '#pipeline-won',
  9  |   '#pipeline-lost',
  10 | ];
  11 | 
  12 | test.describe('pipeline', () => {
  13 |   test('pipeline section shows six stage columns', async ({ page }) => {
  14 |     await page.goto('/');
> 15 |     await page.click('#nav-pipeline');
     |                ^ Error: page.click: Test timeout of 10000ms exceeded.
  16 |     await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
  17 |     await expect(page.locator('#pipeline-board')).toBeVisible();
  18 | 
  19 |     for (const id of STAGE_COLUMNS) {
  20 |       await expect(page.locator(id)).toBeVisible();
  21 |     }
  22 |   });
  23 | 
  24 |   test('changing a deal stage on the pipeline board moves its card and is confirmed by GET /api/deals', async ({ page, request }) => {
  25 |     const stamp = Date.now();
  26 |     const name = `E2E Board Deal ${stamp}`;
  27 | 
  28 |     const createRes = await request.post('/api/deals', {
  29 |       data: { name, stage: 'New', value_cents: 80000 },
  30 |     });
  31 |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  32 |     const created = await createRes.json();
  33 | 
  34 |     await page.goto('/');
  35 |     await page.click('#nav-pipeline');
  36 |     await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
  37 | 
  38 |     const card = page.locator('#pipeline-prospecting .pipeline-card', { hasText: name });
  39 |     await expect(card).toHaveCount(1);
  40 | 
  41 |     const [updateRes] = await Promise.all([
  42 |       page.waitForResponse((r) => r.url().endsWith(`/api/deals/${created.id}`) && r.request().method() === 'PUT'),
  43 |       card.locator('select').selectOption('Proposal'),
  44 |     ]);
  45 |     expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBe(200);
  46 | 
  47 |     await expect(page.locator('#pipeline-proposal .pipeline-card', { hasText: name })).toHaveCount(1);
  48 |     await expect(page.locator('#pipeline-prospecting .pipeline-card', { hasText: name })).toHaveCount(0);
  49 | 
  50 |     const listRes = await request.get('/api/deals');
  51 |     expect(listRes.status()).toBe(200);
  52 |     const deals = await listRes.json();
  53 |     const found = deals.find((d: { id: number }) => d.id === created.id);
  54 |     expect(found).toBeDefined();
  55 |     expect(found.stage).toBe('Proposal');
  56 |   });
  57 | 
  58 |   test('a deal created with a stage is returned by GET /api/deals with that stage', async ({ request }) => {
  59 |     const stamp = Date.now();
  60 |     const name = `E2E Pipeline Deal ${stamp}`;
  61 | 
  62 |     // The API stage vocabulary is the SPEC pipeline (New, Qualified, Proposal, Negotiation, Won, Lost).
  63 |     const createRes = await request.post('/api/deals', {
  64 |       data: { name, stage: 'Proposal', value_cents: 250000 },
  65 |     });
  66 |     expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
  67 | 
  68 |     const listRes = await request.get('/api/deals');
  69 |     expect(listRes.status()).toBe(200);
  70 |     const deals = await listRes.json();
  71 |     const created = deals.find((d: { name: string }) => d.name === name);
  72 |     expect(created).toBeDefined();
  73 |     expect(created.stage).toBe('Proposal');
  74 |   });
  75 | });
```