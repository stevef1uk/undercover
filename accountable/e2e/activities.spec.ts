import { test, expect } from '@playwright/test';

test.describe('activities', () => {
  test('activities API returns a JSON list', async ({ request }) => {
    const res = await request.get('/api/activities');
    expect(res.status()).toBe(200);
    const body = await res.json();
    expect(Array.isArray(body)).toBe(true);
  });
});