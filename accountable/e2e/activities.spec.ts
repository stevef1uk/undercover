import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123'; // allow-secret: demo teammate seed password defined in SPEC.md/backend.md (test fixture, not a real credential)

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

function todayISO(): string {
  return new Date().toISOString().slice(0, 10);
}

test.describe('activities', () => {
  test('activities API returns a JSON list', async ({ page }) => {
    await signIn(page);
    const res = await page.request.get('/api/activities');
    expect(res.status()).toBe(200);
    const body = await res.json();
    expect(Array.isArray(body)).toBe(true);
  });

  test('logging an activity against a deal appears in the activity list', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const dealName = `E2E Activity Deal ${stamp}`;
    const description = `E2E Logged call ${stamp}`;

    const dealRes = await page.request.post('/api/deals', {
      data: { name: dealName, stage: 'New', value_cents: 100000 },
    });
    expect(dealRes.status(), `POST /api/deals body: ${await dealRes.text()}`).toBe(201);
    const deal = await dealRes.json();

    const createRes = await page.request.post('/api/activities', {
      data: {
        type: 'call',
        description,
        happened_at: new Date().toISOString(),
        deal_id: deal.id,
      },
    });
    expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();
    expect(created.type).toBe('call');
    expect(created.deal_id).toBe(deal.id);
    expect(created.done).toBe(false);

    const listRes = await page.request.get('/api/activities');
    expect(listRes.status()).toBe(200);
    const activities = await listRes.json();
    const found = activities.find((a: { description: string }) => a.description === description);
    expect(found, 'logged activity should be in GET /api/activities').toBeTruthy();
  });

  test('a follow-up activity shows on the Dashboard and can be marked done', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const description = `E2E Follow-up ${stamp}`;

    const createRes = await page.request.post('/api/activities', {
      data: {
        type: 'note',
        description,
        happened_at: new Date().toISOString(),
        follow_up: todayISO(),
      },
    });
    expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    // A follow-up dated today is in the Dashboard follow-up lists (overdue or
    // upcoming, depending on the time of day). Accept either list.
    await page.goto('/');
    await expect.poll(async () => {
      const upcoming = (await page.locator('#dash-upcoming').textContent()) ?? '';
      const overdue = (await page.locator('#dash-overdue').textContent()) ?? '';
      return upcoming + overdue;
    }).toContain(description);

    // Mark it done via the API (architecture: PUT returns 200).
    const updateRes = await page.request.put(`/api/activities/${created.id}`, {
      data: { ...created, done: true },
    });
    expect(updateRes.status(), `PUT /api/activities body: ${await updateRes.text()}`).toBe(200);

    // It is removed from the open follow-up list.
    await page.goto('/');
    await expect(page.locator('#dash-upcoming')).not.toContainText(description);
  });
});