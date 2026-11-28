# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: organizations.spec.ts >> organizations >> creating an organization via the form adds it to the organizations table
- Location: e2e/organizations.spec.ts:4:7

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
  3  | test.describe('organizations', () => {
  4  |   test('creating an organization via the form adds it to the organizations table', async ({ page }) => {
  5  |     const stamp = Date.now();
  6  |     const name = `E2E Org Form ${stamp}`;
  7  | 
  8  |     await page.goto('/');
> 9  |     await page.click('#nav-organizations');
     |                ^ Error: page.click: Test timeout of 10000ms exceeded.
  10 |     await expect(page.locator('#section-organizations')).toHaveClass(/active/);
  11 | 
  12 |     await page.fill('#organization-name', name);
  13 |     await page.fill('#organization-industry', 'Software');
  14 |     await page.fill('#organization-website', `https://e2e-${stamp}.example.com`);
  15 | 
  16 |     // Wait for the POST so a server-side rejection is reported with its body.
  17 |     const [createRes] = await Promise.all([
  18 |       page.waitForResponse((r) => r.url().endsWith('/api/organizations') && r.request().method() === 'POST'),
  19 |       page.click('#organization-submit'),
  20 |     ]);
  21 |     expect(createRes.status(), `POST /api/organizations body: ${await createRes.text()}`).toBe(201);
  22 | 
  23 |     await expect(page.locator('#organization-error')).toHaveText('');
  24 |     await expect(page.locator('#organizations-tbody')).toContainText(name);
  25 |     await expect(page.locator('#organizations-empty')).toHaveClass(/hidden/);
  26 |   });
  27 | 
  28 |   test('editing an organization updates its row in the organizations table', async ({ page, request }) => {
  29 |     const stamp = Date.now();
  30 |     const name = `E2E Edit Org ${stamp}`;
  31 |     const renamed = `E2E Renamed Org ${stamp}`;
  32 | 
  33 |     const seedRes = await request.post('/api/organizations', { data: { name, industry: 'Retail' } });
  34 |     expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
  35 |     const seeded = await seedRes.json();
  36 | 
  37 |     await page.goto('/');
  38 |     await page.click('#nav-organizations');
  39 |     await expect(page.locator('#section-organizations')).toHaveClass(/active/);
  40 | 
  41 |     const row = page.locator('#organizations-tbody tr', { hasText: name });
  42 |     await expect(row).toHaveCount(1);
  43 |     await row.getByRole('button', { name: 'Edit' }).click();
  44 | 
  45 |     await expect(page.locator('#organization-id')).toHaveValue(String(seeded.id));
  46 |     await expect(page.locator('#organization-name')).toHaveValue(name);
  47 |     await page.fill('#organization-name', renamed);
  48 | 
  49 |     const [updateRes] = await Promise.all([
  50 |       page.waitForResponse((r) => r.url().endsWith(`/api/organizations/${seeded.id}`) && r.request().method() === 'PUT'),
  51 |       page.click('#organization-submit'),
  52 |     ]);
  53 |     expect(updateRes.status(), `PUT /api/organizations body: ${await updateRes.text()}`).toBe(200);
  54 | 
  55 |     await expect(page.locator('#organizations-tbody')).toContainText(renamed);
  56 |     await expect(page.locator('#organizations-tbody')).not.toContainText(name);
  57 |   });
  58 | 
  59 |   test('deleting an organization removes it and the empty state appears when none remain', async ({ page, request }) => {
  60 |     const stamp = Date.now();
  61 |     const name = `E2E Delete Org ${stamp}`;
  62 | 
  63 |     const seedRes = await request.post('/api/organizations', { data: { name } });
  64 |     expect(seedRes.status(), `POST /api/organizations body: ${await seedRes.text()}`).toBe(201);
  65 |     const seeded = await seedRes.json();
  66 | 
  67 |     await page.goto('/');
  68 |     await page.click('#nav-organizations');
  69 |     await expect(page.locator('#section-organizations')).toHaveClass(/active/);
  70 | 
  71 |     const row = page.locator('#organizations-tbody tr', { hasText: name });
  72 |     await expect(row).toHaveCount(1);
  73 | 
  74 |     // The delete button asks for confirmation via window.confirm; accept it.
  75 |     page.once('dialog', (dialog) => dialog.accept());
  76 |     const [deleteRes] = await Promise.all([
  77 |       page.waitForResponse((r) => r.url().endsWith(`/api/organizations/${seeded.id}`) && r.request().method() === 'DELETE'),
  78 |       row.getByRole('button', { name: 'Delete' }).click(),
  79 |     ]);
  80 |     expect(deleteRes.status(), `DELETE /api/organizations body: ${await deleteRes.text()}`).toBe(204);
  81 | 
  82 |     await expect(page.locator('#organizations-tbody')).not.toContainText(name);
  83 | 
  84 |     // Other specs share the server and may leave organizations behind, so
  85 |     // deterministically serve an empty list to check the empty-state display.
  86 |     await page.route('**/api/organizations', (route) => {
  87 |       if (route.request().method() === 'GET') {
  88 |         return route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
  89 |       }
  90 |       return route.continue();
  91 |     });
  92 |     await page.reload();
  93 |     await page.click('#nav-organizations');
  94 |     await expect(page.locator('#organizations-tbody tr')).toHaveCount(0);
  95 |     await expect(page.locator('#organizations-empty')).not.toHaveClass(/hidden/);
  96 |   });
  97 | });
```