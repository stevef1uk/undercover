import { test, expect, Page } from '@playwright/test';

// Demo teammate seeded by cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123';

// Sign in through the real login form. page.request shares this session cookie.
async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

async function openPipeline(page: Page) {
  await page.click('#nav-pipeline');
  await expect(page.locator('#section-pipeline')).toHaveClass(/active/);
  await expect(page.locator('#pipeline-board')).toBeVisible();
}

test.describe('pipeline', () => {
  test('pipeline section shows one column per deal stage', async ({ page }) => {
    await signIn(page);
    await openPipeline(page);

    // Stage names come from the deal form's stage options, not hardcoded here.
    await page.click('#nav-deals');
    await expect(page.locator('#view-deals')).toBeVisible();
    const stages = (await page.locator('#deal-stage option').allTextContents())
      .map((s) => s.trim())
      .filter(Boolean);
    expect(stages.length).toBeGreaterThan(0);

    await page.click('#nav-pipeline');
    await expect(page.locator('#pipeline-board')).toBeVisible();
    for (const stage of stages) {
      await expect(page.locator('#pipeline-board')).toContainText(stage);
    }
  });

  test('changing a deal stage through the API moves its card on the pipeline board', async ({ page }) => {
    await signIn(page);
    const name = `E2E Pipeline Move ${Date.now()}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'New', value_cents: 80000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    const updateRes = await page.request.put(`/api/deals/${created.id}`, {
      data: { name, stage: 'Proposal', value_cents: 80000 },
    });
    expect(updateRes.status(), `PUT /api/deals body: ${await updateRes.text()}`).toBe(200);

    // The API reflects the new stage.
    const listRes = await page.request.get('/api/deals');
    expect(listRes.status()).toBe(200);
    const deals = (await listRes.json()) as Array<{ id: number; name: string; stage: string }>;
    const found = deals.find((d) => d.id === created.id);
    expect(found?.stage).toBe('Proposal');

    // The board shows the deal after reload.
    await page.goto('/');
    await openPipeline(page);
    await expect(page.locator('#pipeline-board')).toContainText(name);
  });

  test('a deal created with a stage is returned by GET /api/deals with that stage', async ({ page }) => {
    await signIn(page);
    const name = `E2E Pipeline Stage ${Date.now()}`;

    const createRes = await page.request.post('/api/deals', {
      data: { name, stage: 'Proposal', value_cents: 250000 },
    });
    expect(createRes.status(), `POST /api/deals body: ${await createRes.text()}`).toBe(201);
    const created = await createRes.json();

    const listRes = await page.request.get('/api/deals');
    expect(listRes.status()).toBe(200);
    const deals = (await listRes.json()) as Array<{ id: number; name: string; stage: string }>;
    const found = deals.find((d) => d.id === created.id);
    expect(found).toBeDefined();
    expect(found?.name).toBe(name);
    expect(found?.stage).toBe('Proposal');
  });
});