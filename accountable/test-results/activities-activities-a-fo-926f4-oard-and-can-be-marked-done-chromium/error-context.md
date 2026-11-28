# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: activities.spec.ts >> activities >> a follow-up activity shows on the Dashboard and can be marked done
- Location: e2e/activities.spec.ts:61:7

# Error details

```
Error: expect(locator).toContainText(expected) failed

Locator: locator('#dash-upcoming')
Expected substring: "E2E Follow-up 1795890148207"
Received string:    ""
Timeout: 5000ms

Call log:
  - Expect "toContainText" with timeout 5000ms
  - waiting for locator('#dash-upcoming')
    14 × locator resolved to <ul class="followups" id="dash-upcoming"></ul>
       - unexpected value ""

```

```yaml
- banner:
  - navigation:
    - button "Dashboard"
    - button "Organizations"
    - button "Contacts"
    - button "Deals"
    - button "Pipeline"
  - searchbox "Search contacts, orgs, deals"
  - button "Toggle dark mode": Dark
  - button "AR"
- main:
  - heading "Dashboard" [level=2]
  - text: Expected revenue $1,000 Won this month $0 Open pipeline value $0 Open deals 0
  - heading "Stage breakdown" [level=3]
  - heading "Overdue follow-ups" [level=3]
  - list
  - heading "Upcoming follow-ups" [level=3]
  - list
  - heading "Stage totals" [level=3]
  - list:
    - listitem: New $1,000
    - listitem: Qualified $0
    - listitem: Proposal $0
    - listitem: Negotiation $0
    - listitem: Won $0
    - listitem: Lost $0
```

# Test source

```ts
  1  | import { test, expect, Page } from '@playwright/test';
  2  | 
  3  | // Demo teammate seeded by cmd/server/main.go seedTeammates.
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
  15 | function todayISO(): string {
  16 |   return new Date().toISOString().slice(0, 10);
  17 | }
  18 | 
  19 | test.describe('activities', () => {
  20 |   test('activities API returns a JSON list', async ({ page }) => {
  21 |     await signIn(page);
  22 |     const res = await page.request.get('/api/activities');
  23 |     expect(res.status()).toBe(200);
  24 |     const body = await res.json();
  25 |     expect(Array.isArray(body)).toBe(true);
  26 |   });
  27 | 
  28 |   test('logging an activity against a deal appears in the activity list', async ({ page }) => {
  29 |     await signIn(page);
  30 |     const stamp = Date.now();
  31 |     const dealName = `E2E Activity Deal ${stamp}`;
  32 |     const description = `E2E Logged call ${stamp}`;
  33 | 
  34 |     const dealRes = await page.request.post('/api/deals', {
  35 |       data: { name: dealName, stage: 'New', value_cents: 100000 },
  36 |     });
  37 |     expect(dealRes.status(), `POST /api/deals body: ${await dealRes.text()}`).toBe(201);
  38 |     const deal = await dealRes.json();
  39 | 
  40 |     const createRes = await page.request.post('/api/activities', {
  41 |       data: {
  42 |         type: 'call',
  43 |         description,
  44 |         happened_at: new Date().toISOString(),
  45 |         deal_id: deal.id,
  46 |       },
  47 |     });
  48 |     expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
  49 |     const created = await createRes.json();
  50 |     expect(created.type).toBe('call');
  51 |     expect(created.deal_id).toBe(deal.id);
  52 |     expect(created.done).toBe(false);
  53 | 
  54 |     const listRes = await page.request.get('/api/activities');
  55 |     expect(listRes.status()).toBe(200);
  56 |     const activities = await listRes.json();
  57 |     const found = activities.find((a: { description: string }) => a.description === description);
  58 |     expect(found, 'logged activity should be in GET /api/activities').toBeTruthy();
  59 |   });
  60 | 
  61 |   test('a follow-up activity shows on the Dashboard and can be marked done', async ({ page }) => {
  62 |     await signIn(page);
  63 |     const stamp = Date.now();
  64 |     const description = `E2E Follow-up ${stamp}`;
  65 | 
  66 |     const createRes = await page.request.post('/api/activities', {
  67 |       data: {
  68 |         type: 'note',
  69 |         description,
  70 |         happened_at: new Date().toISOString(),
  71 |         follow_up: todayISO(),
  72 |       },
  73 |     });
  74 |     expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
  75 |     const created = await createRes.json();
  76 | 
  77 |     // Follow-up is visible in the Dashboard upcoming list.
  78 |     await page.goto('/');
> 79 |     await expect(page.locator('#dash-upcoming')).toContainText(description);
     |                                                  ^ Error: expect(locator).toContainText(expected) failed
  80 | 
  81 |     // Mark it done via the API (architecture: PUT returns 200).
  82 |     const updateRes = await page.request.put(`/api/activities/${created.id}`, {
  83 |       data: { ...created, done: true },
  84 |     });
  85 |     expect(updateRes.status(), `PUT /api/activities body: ${await updateRes.text()}`).toBe(200);
  86 | 
  87 |     // It is removed from the open follow-up list.
  88 |     await page.goto('/');
  89 |     await expect(page.locator('#dash-upcoming')).not.toContainText(description);
  90 |   });
  91 | });
```