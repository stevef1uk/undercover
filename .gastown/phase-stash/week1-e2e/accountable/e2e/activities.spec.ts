import { test, expect } from '@playwright/test';

test.describe('activities', () => {
  test('activities API returns a JSON list', async ({ request }) => {
    const res = await request.get('/api/activities');
    expect(res.status()).toBe(200);
    const body = await res.json();
    expect(Array.isArray(body)).toBe(true);
  });

  test('logging an activity against a deal appears in the activity list', async ({ request }) => {
    const stamp = Date.now();
    const dealName = `E2E Activity Deal ${stamp}`;
    const description = `E2E Logged call ${stamp}`;

    const dealRes = await request.post('/api/deals', {
      data: { name: dealName, stage: 'New', value_cents: 100000 },
    });
    expect(dealRes.status(), `POST /api/deals body: ${await dealRes.text()}`).toBe(201);
    const deal = await dealRes.json();

    const createRes = await request.post('/api/activities', {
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

    const listRes = await request.get('/api/activities');
    expect(listRes.status()).toBe(200);
    const activities = await listRes.json();
    const found = activities.find((a: { description: string }) => a.description === description);
    expect(found).toBeDefined();
    expect(found.deal_id).toBe(deal.id);
  });

  test('a follow-up activity shows on the Dashboard and can be marked done', async ({ page, request }) => {
    const stamp = Date.now();
    const description = `E2E Follow-up ${stamp}`;
    const followUp = '2030-01-15';

    const createRes = await request.post('/api/activities', {
      data: {
        type: 'email',
        description,
        happened_at: new Date().toISOString(),
        follow_up: followUp,
      },
    });
    expect(createRes.status(), `POST /api/activities body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    await page.goto('/');
    await expect(page.locator('#section-dashboard')).toHaveClass(/active/);
    await expect(page.locator('#dashboard-followups-list')).toContainText(description);

    const updateRes = await request.put(`/api/activities/${created.id}`, {
      data: {
        type: 'email',
        description,
        happened_at: created.happened_at,
        follow_up: followUp,
        done: true,
      },
    });
    expect(updateRes.status(), `PUT /api/activities body: ${await updateRes.text()}`).toBe(200);
    const updated = await updateRes.json();
    expect(updated.done).toBe(true);

    const listRes = await request.get('/api/activities');
    const activities = await listRes.json();
    const found = activities.find((a: { id: number }) => a.id === created.id);
    expect(found).toBeDefined();
    expect(found.done).toBe(true);
  });
});