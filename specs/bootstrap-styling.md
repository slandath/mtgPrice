# Bootstrap 5.3 UI styling

**Status:** Proposed (accepted via `go` to start)
**Date:** 2026-12-06

## Goal

Style the six server-rendered pages (layout, welcome, inventory index/create/edit,
login, dashboard) with Bootstrap 5.3.9: opinionated, mobile-first components with
documented ARIA patterns, carrying over the old app's identity (emerald navbar,
stone neutrals, Arial stack).

## Success Criteria

- Every page uses the shared layout with a Bootstrap navbar, container, and
  dismissible flash alert; no page shows unstyled browser defaults.
- Inventory renders as a responsive Bootstrap table (`table`, `th scope`,
  caption), forms use labeled controls with `aria-describedby` error text,
  provider buttons are real `btn` variants.
- Keyboard pass: tab order follows the visual order, all controls have accessible
  names, errors are announced with the fields they belong to.
- `npm run build`, `go vet`, and `go test ./...` pass; production image build
  unchanged.

## Approach

Bootstrap 5.3.9 (stable November 2026; 6.x is alpha and out of scope) via npm,
bundled by the existing Vite chain — CSS only, no Bootstrap JS or Popper, since
none of our pages need dropdowns, modals, or tooltips. Theming through Bootstrap
CSS variables (`--bs-primary`, `--bs-body-bg`, `--bs-font-sans`) mapped to the
old palette, not a custom build. Taste constraints apply: no gradients, no
look-alike cards, real type hierarchy, motion respecting
`prefers-reduced-motion`. No dark mode, no new pages, no React-toolchain removal
(separate deferred slice).

Key decisions:

- Bootstrap over DaisyUI: stronger ARIA documentation and first-class
  table/card/button variants; DaisyUI was the low-churn runner-up but ties us to
  Tailwind's cadence for a thinner accessibility story.
- Bootstrap over staying with Tailwind: utility soup is the opposite of the
  opinionated, ARIA-first direction requested.
- CSS-only integration: keeps the bundle small and avoids a JS story the
  server-rendered pages do not need; revisit only if a page genuinely needs a
  Bootstrap JS behavior.

## Steps

1. Swap the chain: `npm install bootstrap@5.3.9` (exact pin), rewrite
   `resources/css/app.css` to import Bootstrap plus variable overrides (primary
   → emerald-800, body bg → stone-100, sans → Arial/Helvetica), remove the
   `tailwindcss()` plugin from `vite.config.ts`, rebuild. Layout gets the `vite`
   stylesheet link here.
2. Layout, nav, flash: Bootstrap navbar (brand, links, `aria-current`),
   container, alert banner for `session "status"`, welcome adopts the shared
   layout.
3. Inventory table: responsive wrapper, caption, scoped headers, numeric
   alignment, per-row Edit / Fetch price / Delete buttons with accessible names;
   create/edit forms with labeled controls and existing error spans wired via
   `aria-describedby`.
4. Login, dashboard: provider links as `btn` variants, dashboard totals, logout
   button; no custom components beyond what Bootstrap provides.

## Validation Plan

- After each step: `npm run build` (bundle compiles, manifest resolves in
  layout), `go test ./...` (views still render).
- Final: screenshot every page in a real browser at desktop and ~390px widths —
  hierarchy, contrast, no horizontal overflow on the table; keyboard walkthrough
  of login → inventory → edit form checking focus order and announced labels;
  production container boot check for the manifest link.
- Highest-risk check: the Vite manifest + layout link in production — the chain
  change makes this the step to watch, not the class names.

## Risks / Open Questions

- Bootstrap 6 alpha exists upstream; the exact 5.3.9 pin insulates the build
  until a deliberate upgrade.
- If a future page needs a Bootstrap JS behavior (modal, dropdown), that
  reopens the CSS-only decision and adds the JS bundle via Vite.
