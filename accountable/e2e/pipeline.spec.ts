import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123'; // allow-secret: demo teammate seed password defined in SPEC.md/backend.md (test fixture, not a real credential)

const CURRENCY = /^\$[\d,]+\.\d{2}$/;

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

async function openPipeline(page: Page) {
  await page.click('#nav-pipeline');
  await expect(page.locator('#view-pipeline')).toBeVisible();
  await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
}

function columnFor(page: Page, stage: string) {
  return page.locator('.pipeline-column', {
    has: page.locator('h3', { hasText: new RegExp(`^${stage}$`) }),
  });
}

test.describe('pipeline', () => {
  test('pipeline view shows the board and KPI totals via the nav control', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await signIn(page);
    await openPipeline(page);

    await expect(page.locator('#pipeline-board')).toBeVisible();
    await expect(page.locator('#pipeline-open-value')).toHaveText(CURRENCY);
    await expect(page.locator('#pipeline-expected-value')).toHaveText(CURRENCY);

    expect(pageErrors).toEqual([]);
  });

  test('pipeline KPIs re-render as formatted currency after leaving and returning via nav', async ({ page }) => {
    await signIn(page);
    await openPipeline(page);
    await expect(page.locator('#pipeline-open-value')).toHaveText(CURRENCY);

    // Leave and return through the real nav control so the board is re-rendered.
    await page.click('#nav-dashboard');
    await expect(page.locator('#view-dashboard')).toBeVisible();
    await openPipeline(page);

    await expect.poll(async () => (await page.locator('#pipeline-open-value').textContent()) ?? '')
      .toMatch(CURRENCY);
    await expect(page.locator('#pipeline-expected-value')).toHaveText(CURRENCY);
  });

  test('a deal whose stage changes moves its card to the new column and the deal list confirms it', async ({ page }) => {
    await signIn(page);
    const stamp = Date.now();
    const name = `E2E Pipeline Deal ${stamp}`;
    // Stages are a fixed set enforced by the API: New, Qualified, Proposal, Negotiation, Won, Lost.
    const fromStage = 'New';
    const toStage = 'Negotiation';

    // Create the deal in the first stage through the API.
    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: fromStage, value_cents: 125000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    await openPipeline(page);
    await expect(columnFor(page, fromStage).locator('li', { hasText: name })).toHaveCount(1);
    await expect(columnFor(page, toStage).locator('li', { hasText: name })).toHaveCount(0);

    // Change the stage (no stage control exists on the board, so the update goes through the API).
    const updateRes = await page.request.put(`/api/deals/${created.id}`, {
      data: { name, stage: toStage, value_cents: 125000, probability: 0 },
    });
    expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBe(200);

    // The deal list reflects the new stage.
    await page.click('#nav-deals');
    await expect(page.locator('#view-deals')).toBeVisible();
    await page.fill('#deal-filter', name);
    await expect(page.locator('#deal-table-body tr', { hasText: name })).toContainText(toStage);

    // Returning to the board moves the card out of the old column and into the new one.
    await openPipeline(page);
    await expect(columnFor(page, toStage).locator('li', { hasText: name })).toHaveCount(1);
    await expect(columnFor(page, fromStage).locator('li', { hasText: name })).toHaveCount(0);
  });
});
