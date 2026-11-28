# Implementation plan: core-ui phase

Active phase: core-ui. Required files: accountable/web/index.html, accountable/web/app.js, accountable/web/style.css.
No beads are closed for this phase. Foundation-phase beads are out of scope here.

## Bead map

### crm-aw2: accountable/web/index.html
- Scope: Single-page shell for the CRM UI with navigation to Dashboard, Organizations, Contacts, Deals, and Pipeline views.
- Architecture: architecture.md, core-ui section, static web layer.
- Status: in_progress (bd list --limit=0 ). Polecat completes or verifies it.
- Acceptance: the file contains the literal words "dashboard", "organizations", "contacts", "deals", and "pipeline" (case-insensitive).
- Acceptance: the file references accountable/web/app.js and accountable/web/style.css with relative paths.
- Verify: grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html

### crm-wj0: accountable/web/app.js
- Scope: Client-side logic for view switching and rendering entity lists per SPEC core-ui behavior.
- Architecture: architecture.md, core-ui section, client behavior.
- Status: open, rework required. A syntax error exists at line 172 and must be fixed before this bead can close.
- Acceptance: node --check accountable/web/app.js exits 0.
- Acceptance: no functionality is stubbed; every view named in SPEC has a render path.
- Verify: node --check accountable/web/app.js

### crm-3km: accountable/web/style.css
- Scope: Stylesheet for the layout, navigation, tables, and forms of the core-ui views.
- Architecture: architecture.md, core-ui section, styling.
- Status: open. The file exists on disk (4409 bytes, written 11:18). The Polecat verifies its content against SPEC and closes the bead.
- Acceptance: the file is non-empty and covers the layout classes used by index.html and app.js.
- Verify: test -s accountable/web/style.css

## Ordering
1. crm-aw2 (index.html) defines the DOM hooks.
2. crm-wj0 (app.js) binds to those hooks and must pass node --check.
3. crm-3km (style.css) styles the rendered markup.

## Future considerations
- Backend API wiring for the core-ui views belongs to later phases.
