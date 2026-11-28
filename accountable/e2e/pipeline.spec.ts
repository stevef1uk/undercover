import { test, expect } from '@playwright/test';

const STAGE_COLUMNS = [
  '#pipeline-prospecting',
  '#pipeline-qualification',
  '#pipeline-proposal',
  '#pipeline-negotiation',
  '#pipeline-won',
  '#pipeline-lost',
];

test.describe('pipeline', () => {
  test('pipeline section shows six stage columns', async ({ page }) => {
    await page.goto('/');
    await page.click('#nav-pipeline');
    await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
    await expect(page.locator('#pipeline-board')).toBeVisible();

    for (const id of STAGE_COLUMNS) {
      await expect(page.locator(id)).toBeVisible();
    }
  });

  test('a deal created with a stage is returned by GET /api/deals with that stage', async ({ request }) => {
    const stamp = Date.now();
    const name = `E2E Pipeline Deal ${stamp}`;

    // The API stage vocabulary is the SPEC pipeline (New, Qualified, Proposal, Negotiation, Won, Lost).
    const createRes = await request.post('/api/deals', {
      data: { name, stage: 'Proposal', value_cents: 250000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);

    const listRes = await request.get('/api/deals');
    expect(listRes.status()).toBe(200);
    const deals = await listRes.json();
    const created = deals.find((d: { name: string }) => d.name === name);
    expect(created).toBeDefined();
    expect(created.stage).toBe('Proposal');
  });
});