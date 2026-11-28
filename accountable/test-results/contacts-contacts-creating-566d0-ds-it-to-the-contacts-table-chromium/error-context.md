# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: contacts.spec.ts >> contacts >> creating a contact via the form adds it to the contacts table
- Location: e2e/contacts.spec.ts:4:7

# Error details

```
Error: POST /api/contacts body: {"error":"invalid input: malformed JSON: json: cannot unmarshal string into Go struct field crmContactIn.organization_id of type int64"}


expect(received).toBe(expected) // Object.is equality

Expected: 201
Received: 400
```

# Page snapshot

```yaml
- generic [ref=e1]:
  - banner [ref=e2]:
    - heading "Accountable CRM" [level=1] [ref=e3]
    - navigation [ref=e4]:
      - button "Dashboard" [ref=e5] [cursor=pointer]
      - button "Organizations" [ref=e6] [cursor=pointer]
      - button "Contacts" [ref=e7] [cursor=pointer]
      - button "Deals" [ref=e8] [cursor=pointer]
      - button "Pipeline" [ref=e9] [cursor=pointer]
  - main [ref=e10]:
    - generic [ref=e11]:
      - heading "Contacts" [level=2] [ref=e12]
      - generic [ref=e13]:
        - generic [ref=e14]:
          - text: Name
          - textbox "Name" [ref=e15]: E2E Contact 1795867027120
        - generic [ref=e16]:
          - text: Email
          - textbox "Email" [ref=e17]: e2e-1795867027120@example.com
        - generic [ref=e18]:
          - text: Phone
          - textbox "Phone" [ref=e19]
        - generic [ref=e20]:
          - text: Organization
          - combobox "Organization" [ref=e21]:
            - option "None"
            - option "qa-smoke" [selected]
            - option "E2E Org 1795867025644"
            - option "E2E Org 1795867027120"
        - generic [ref=e22]:
          - text: Status
          - combobox "Status" [ref=e23]:
            - option "Lead" [selected]
            - option "Active"
            - option "Inactive"
        - button "Create Contact" [active] [ref=e24] [cursor=pointer]
      - alert [ref=e25]: "invalid input: malformed JSON: json: cannot unmarshal string into Go struct field crmContactIn.organization_id of type int64"
      - table [ref=e26]:
        - rowgroup [ref=e27]:
          - row [ref=e28]:
            - columnheader "Name" [ref=e29]
            - columnheader "Email" [ref=e30]
            - columnheader "Phone" [ref=e31]
            - columnheader "Organization" [ref=e32]
            - columnheader "Status" [ref=e33]
            - columnheader "Actions" [ref=e34]
        - rowgroup [ref=e35]:
          - row [ref=e36]:
            - cell "qa-smoke" [ref=e37]
            - cell [ref=e38]
            - cell [ref=e39]
            - cell [ref=e40]
            - cell [ref=e41]:
              - button "Delete" [ref=e42] [cursor=pointer]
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
> 32 |     expect(createRes.status(), `POST /api/contacts body: ${await createRes.text()}`).toBe(201);
     |                                                                                      ^ Error: POST /api/contacts body: {"error":"invalid input: malformed JSON: json: cannot unmarshal string into Go struct field crmContactIn.organization_id of type int64"}
  33 | 
  34 |     await expect(page.locator('#contact-error')).toHaveText('');
  35 |     await expect(page.locator('#contacts-tbody')).toContainText(name);
  36 |     await expect(page.locator('#contacts-empty')).toHaveClass(/hidden/);
  37 |   });
  38 | });
```