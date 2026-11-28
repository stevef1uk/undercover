# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: contacts.spec.ts >> contacts >> deleting a contact removes it from the contacts table
- Location: e2e/contacts.spec.ts:71:7

# Error details

```
Error: POST /api/contacts body: {"error":"not signed in"}


expect(received).toBe(expected) // Object.is equality

Expected: 201
Received: 401
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | test.describe('contacts', () => {
  4  |   test('creating a contact via the form adds it to the contacts table', async ({ page, request }) => {
  5  |     const stamp = Date.now();
  6  |     const orgName = `E2E Org ${stamp}`;
  7  |     const name = `E2E Contact ${stamp}`;
  8  | 
  9  |     // Seed an organization so the contact form has a real organization to link.
  10 |     const orgRes = await request.post('/api/organizations', { data: { name: orgName } });
  11 |     expect(orgRes.status()).toBe(201);
  12 | 
  13 |     await page.goto('/');
  14 |     await page.click('#nav-contacts');
  15 |     await expect(page.locator('#section-contacts')).toHaveClass(/active/);
  16 | 
  17 |     // Wait for the organization select to be populated with a real option.
  18 |     await page.waitForFunction(() => {
  19 |       const sel = document.getElementById('contact-organization-id') as HTMLSelectElement | null;
  20 |       return !!sel && Array.from(sel.options).some((o) => o.value !== '');
  21 |     });
  22 |     await page.selectOption('#contact-organization-id', { index: 1 });
  23 | 
  24 |     await page.fill('#contact-name', name);
  25 |     await page.fill('#contact-email', `e2e-${stamp}@example.com`);
  26 | 
  27 |     // Wait for the POST to complete so a server-side rejection is reported directly.
  28 |     const [createRes] = await Promise.all([
  29 |       page.waitForResponse((r) => r.url().endsWith('/api/contacts') && r.request().method() === 'POST'),
  30 |       page.click('#contact-submit'),
  31 |     ]);
  32 |     expect(createRes.status(), `POST /api/contacts body: ${await createRes.text()}`).toBe(201);
  33 | 
  34 |     await expect(page.locator('#contact-error')).toHaveText('');
  35 |     await expect(page.locator('#contacts-tbody')).toContainText(name);
  36 |     await expect(page.locator('#contacts-empty')).toHaveClass(/hidden/);
  37 |   });
  38 | 
  39 |   test('editing a contact in the table updates its row', async ({ page, request }) => {
  40 |     const stamp = Date.now();
  41 |     const name = `E2E Edit Contact ${stamp}`;
  42 |     const renamed = `E2E Renamed Contact ${stamp}`;
  43 | 
  44 |     const seedRes = await request.post('/api/contacts', {
  45 |       data: { name, email: `edit-${stamp}@example.com`, status: 'lead' },
  46 |     });
  47 |     expect(seedRes.status(), `POST /api/contacts body: ${await seedRes.text()}`).toBe(201);
  48 |     const seeded = await seedRes.json();
  49 | 
  50 |     await page.goto('/');
  51 |     await page.click('#nav-contacts');
  52 |     await expect(page.locator('#section-contacts')).toHaveClass(/active/);
  53 | 
  54 |     const row = page.locator('#contacts-tbody tr', { hasText: name });
  55 |     await expect(row).toHaveCount(1);
  56 |     await row.getByRole('button', { name: 'Edit' }).click();
  57 | 
  58 |     await expect(page.locator('#contact-id')).toHaveValue(String(seeded.id));
  59 |     await page.fill('#contact-name', renamed);
  60 | 
  61 |     const [updateRes] = await Promise.all([
  62 |       page.waitForResponse((r) => r.url().endsWith(`/api/contacts/${seeded.id}`) && r.request().method() === 'PUT'),
  63 |       page.click('#contact-submit'),
  64 |     ]);
  65 |     expect(updateRes.status(), `PUT /api/contacts body: ${await updateRes.text()}`).toBe(200);
  66 | 
  67 |     await expect(page.locator('#contacts-tbody')).toContainText(renamed);
  68 |     await expect(page.locator('#contacts-tbody')).not.toContainText(name);
  69 |   });
  70 | 
  71 |   test('deleting a contact removes it from the contacts table', async ({ page, request }) => {
  72 |     const stamp = Date.now();
  73 |     const name = `E2E Delete Contact ${stamp}`;
  74 | 
  75 |     const seedRes = await request.post('/api/contacts', {
  76 |       data: { name, email: `delete-${stamp}@example.com`, status: 'lead' },
  77 |     });
> 78 |     expect(seedRes.status(), `POST /api/contacts body: ${await seedRes.text()}`).toBe(201);
     |                                                                                  ^ Error: POST /api/contacts body: {"error":"not signed in"}
  79 |     const seeded = await seedRes.json();
  80 | 
  81 |     await page.goto('/');
  82 |     await page.click('#nav-contacts');
  83 |     await expect(page.locator('#section-contacts')).toHaveClass(/active/);
  84 | 
  85 |     const row = page.locator('#contacts-tbody tr', { hasText: name });
  86 |     await expect(row).toHaveCount(1);
  87 | 
  88 |     const [deleteRes] = await Promise.all([
  89 |       page.waitForResponse((r) => r.url().endsWith(`/api/contacts/${seeded.id}`) && r.request().method() === 'DELETE'),
  90 |       row.getByRole('button', { name: 'Delete' }).click(),
  91 |     ]);
  92 |     expect(deleteRes.status(), `DELETE /api/contacts body: ${await deleteRes.text()}`).toBe(204);
  93 | 
  94 |     await expect(page.locator('#contacts-tbody')).not.toContainText(name);
  95 |   });
  96 | });
```