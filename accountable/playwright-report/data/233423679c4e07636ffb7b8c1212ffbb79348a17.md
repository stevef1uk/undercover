# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: search.spec.ts >> global search >> an empty query shows no results
- Location: e2e/search.spec.ts:71:7

# Error details

```
Error: expect(locator).toBeHidden() failed

Locator:  locator('#search-results')
Expected: hidden
Received: visible
Timeout:  5000ms

Call log:
  - Expect "toBeHidden" with timeout 5000ms
  - waiting for locator('#search-results')
    14 × locator resolved to <ul id="search-results" class="search-results"></ul>
       - unexpected value "visible"

```

```yaml
- list
```

# Test source

```ts
  1  | import { test, expect, Page } from '@playwright/test';
  2  | 
  3  | // Seeded teammate from cmd/server/main.go seedTeammates.
  4  | const EMAIL = 'alex@accountable.local';
  5  | const PASSWORD = 'password123';
  6  | 
  7  | async function signIn(page: Page) {
  8  |   await page.goto('/');
  9  |   await page.fill('#login-email', EMAIL);
  10 |   await page.fill('#login-password', PASSWORD);
  11 |   await page.click('#login-submit');
  12 |   await expect(page.locator('#app-shell')).toBeVisible();
  13 | }
  14 | 
  15 | test.describe('global search', () => {
  16 |   test('finds organizations, contacts and deals for a query', async ({ page }) => {
  17 |     await signIn(page);
  18 | 
  19 |     // Seed uniquely named records through the API (shares the signed-in cookie).
  20 |     const token = `Srch${Date.now()}`;
  21 |     const orgRes = await page.request.post('/api/organizations', {
  22 |       data: { name: `${token} Corp`, industry: 'Software' },
  23 |     });
  24 |     expect(orgRes.ok()).toBeTruthy();
  25 |     const org = await orgRes.json();
  26 | 
  27 |     const contactRes = await page.request.post('/api/contacts', {
  28 |       data: { name: `${token} Person`, email: `${token}@example.com`, organization_id: org.id },
  29 |     });
  30 |     expect(contactRes.ok()).toBeTruthy();
  31 | 
  32 |     const dealRes = await page.request.post('/api/deals', {
  33 |       data: { name: `${token} Deal`, stage: 'New', value: 100000, organization_id: org.id },
  34 |     });
  35 |     expect(dealRes.ok()).toBeTruthy();
  36 | 
  37 |     // Type into the real search input and wait for the debounced request to complete.
  38 |     const searchResponse = page.waitForResponse(
  39 |       (r) => r.url().includes('/api/search') && r.url().includes(encodeURIComponent(token)),
  40 |     );
  41 |     await page.fill('#global-search', token);
  42 |     await searchResponse;
  43 | 
  44 |     const results = page.locator('#search-results');
  45 |     await expect(results).toBeVisible();
  46 |     await expect(results).toContainText(`${token} Corp`);
  47 |     await expect(results).toContainText(`${token} Person`);
  48 |     await expect(results).toContainText(`${token} Deal`);
  49 |   });
  50 | 
  51 |   test('debounces requests while the user is typing', async ({ page }) => {
  52 |     await signIn(page);
  53 | 
  54 |     const query = 'debouncecheck';
  55 |     let searchRequests = 0;
  56 |     page.on('request', (req) => {
  57 |       if (req.url().includes('/api/search')) searchRequests++;
  58 |     });
  59 | 
  60 |     // One keystroke every 50ms stays inside the 300ms debounce window.
  61 |     await page.locator('#global-search').pressSequentially(query, { delay: 50 });
  62 | 
  63 |     // Wait for the single trailing debounced request to fire.
  64 |     await page.waitForRequest((req) => req.url().includes('/api/search'));
  65 |     await page.waitForTimeout(500);
  66 | 
  67 |     expect(searchRequests).toBeGreaterThanOrEqual(1);
  68 |     expect(searchRequests).toBeLessThan(query.length);
  69 |   });
  70 | 
  71 |   test('an empty query shows no results', async ({ page }) => {
  72 |     await signIn(page);
  73 | 
  74 |     // A query that matches nothing renders no result items.
  75 |     await page.fill('#global-search', 'zzzz-no-such-record-zzzz');
  76 |     await page.waitForResponse((r) => r.url().includes('/api/search'));
  77 |     await expect(page.locator('#search-results li')).toHaveCount(0);
> 78 |     await expect(page.locator('#search-results')).toBeHidden();
     |                                                   ^ Error: expect(locator).toBeHidden() failed
  79 | 
  80 |     // Clearing the input hides the results list.
  81 |     await page.fill('#global-search', '');
  82 |     await expect(page.locator('#search-results')).toBeHidden();
  83 |     await expect(page.locator('#search-results li')).toHaveCount(0);
  84 |   });
  85 | });
```