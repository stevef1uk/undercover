import { test, expect, Page } from '@playwright/test';

// Seeded teammate from cmd/server/main.go seedTeammates.
const EMAIL = 'alex@accountable.local';
const PASSWORD = 'password123'; // allow-secret: demo teammate seed password defined in SPEC.md/backend.md (test fixture, not a real credential)

async function signIn(page: Page) {
  await page.goto('/');
  await page.fill('#login-email', EMAIL);
  await page.fill('#login-password', PASSWORD);
  await page.click('#login-submit');
  await expect(page.locator('#app-shell')).toBeVisible();
}

test.describe('global search', () => {
  test('finds organizations, contacts and deals for a query', async ({ page }) => {
    await signIn(page);

    // Seed uniquely named records through the API (shares the signed-in cookie).
    const token = `Srch${Date.now()}`;
    const orgRes = await page.request.post('/api/organizations', {
      data: { name: `${token} Corp`, industry: 'Software' },
    });
    expect(orgRes.ok()).toBeTruthy();
    const org = await orgRes.json();

    const contactRes = await page.request.post('/api/contacts', {
      data: { name: `${token} Person`, email: `${token}@example.com`, organization_id: org.id },
    });
    expect(contactRes.ok()).toBeTruthy();

    const dealRes = await page.request.post('/api/deals', {
      data: { name: `${token} Deal`, stage: 'New', value: 100000, organization_id: org.id },
    });
    expect(dealRes.ok()).toBeTruthy();

    // Type into the real search input and wait for the debounced request to complete.
    const searchResponse = page.waitForResponse(
      (r) => r.url().includes('/api/search') && r.url().includes(encodeURIComponent(token)),
    );
    await page.fill('#global-search', token);
    await searchResponse;

    const results = page.locator('#search-results');
    await expect(results).toBeVisible();
    await expect(results).toContainText(`${token} Corp`);
    await expect(results).toContainText(`${token} Person`);
    await expect(results).toContainText(`${token} Deal`);
  });

  test('debounces requests while the user is typing', async ({ page }) => {
    await signIn(page);

    const query = 'debouncecheck';
    let searchRequests = 0;
    page.on('request', (req) => {
      if (req.url().includes('/api/search')) searchRequests++;
    });

    // One keystroke every 50ms stays inside the 300ms debounce window.
    await page.locator('#global-search').pressSequentially(query, { delay: 50 });

    // Wait for the single trailing debounced request to fire.
    await page.waitForRequest((req) => req.url().includes('/api/search'));
    await page.waitForTimeout(500);

    expect(searchRequests).toBeGreaterThanOrEqual(1);
    expect(searchRequests).toBeLessThan(query.length);
  });

  test('a query with no matches shows no result items; clearing the input hides the list', async ({ page }) => {
    await signIn(page);

    // A query that matches nothing renders no result items.
    const searchResponse = page.waitForResponse((r) => r.url().includes('/api/search'));
    await page.fill('#global-search', 'zzzz-no-such-record-zzzz');
    await searchResponse;
    await expect(page.locator('#search-results li')).toHaveCount(0);

    // Clearing the input hides the results list.
    await page.fill('#global-search', '');
    await expect(page.locator('#search-results')).toBeHidden();
    await expect(page.locator('#search-results li')).toHaveCount(0);
  });

  test('clicking a search result navigates to its section and hides the results', async ({ page }) => {
    await signIn(page);

    const token = `Nav${Date.now()}`;
    const orgName = `${token} Corp`;
    const orgRes = await page.request.post('/api/organizations', {
      data: { name: orgName, industry: 'Software' },
    });
    expect(orgRes.ok()).toBeTruthy();

    const searchResponse = page.waitForResponse(
      (r) => r.url().includes('/api/search') && r.url().includes(encodeURIComponent(token)),
    );
    await page.fill('#global-search', token);
    await searchResponse;

    const result = page.locator('#search-results li.search-result', { hasText: orgName });
    await expect(result).toBeVisible();
    await result.click();

    // The click navigates to the organization's section.
    await expect(page.locator('#view-organizations')).toBeVisible();
    await expect(page.locator('#section-organizations')).toHaveClass(/active/);
    await expect(page.locator('#org-table-body')).toContainText(orgName);

    // Selecting a result closes the list and clears the search box.
    await expect(page.locator('#search-results')).toBeHidden();
    await expect(page.locator('#global-search')).toHaveValue('');
  });
});
