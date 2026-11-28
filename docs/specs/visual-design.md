# Visual Design — Accountable (Week 1)

## Color Tokens (`accountable/web/style.css`)

Define CSS custom properties on `:root` (light theme default) and `[data-theme="dark"]`:

- Light theme: `#f8fafc` page background, `#ffffff` surface cards, `#0f172a` primary text, `#475569` secondary text, `#e2e8f0` borders, `#2563eb` primary accent.
- Dark theme: `#0f172a` page background, `#1e293b` surface cards, `#f1f5f9` primary text, `#94a3b8` secondary text, `#334155` borders, `#60a5fa` primary accent.

## Stage Colors

| Stage | Accent |
|---|---|
| New | `#64748b` (slate) |
| Qualified | `#2563eb` (blue) |
| Proposal | `#7c3aed` (violet) |
| Negotiation | `#d97706` (amber) |
| Won | `#16a34a` (green) |
| Lost | `#dc2626` (red) |

## Accessibility & Motion

- All buttons, links, inputs, and cards have a visible `:focus-visible` outline (`2px solid var(--accent)` with `2px` offset).
- Wrap transitions/animations so `@media (prefers-reduced-motion: reduce)` disables non-essential motion.
