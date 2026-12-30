# Bootstrap 5.3 UI styling

**Status:** Proposed (accepted via `go` to start)
**Date:** 2026-12-06
**Amendment (2026-12-30, owner):** the CSS-only, no-Bootstrap-JS decision is withdrawn. The official bundle (`bootstrap.bundle.min.js`, already imported in `resources/js/main.js`) is part of the stack, and any Bootstrap 5.3 component may be used through its documented `data-bs-*` attributes and initialization. Hand-rolled JavaScript for anything Bootstrap provides stays out. A feature that needs JavaScript Bootstrap doesn't provide is flagged `needs-owner`. See the `bootstrap-ui` skill.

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
bundled by the existing Vite chain: the CSS plus the official JS bundle (Popper
included), so every Bootstrap component is available (amended 2026-12-30). Theming through Bootstrap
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
- Bootstrap's own JavaScript, not ours (amended 2026-12-30; originally
  CSS-only): pages use Bootstrap components, including the JS-driven ones
  (collapse, accordion, modal, toast, dropdown, tabs, tooltip), through the
  official bundle. No hand-rolled JavaScript for anything a Bootstrap
  component does. JavaScript for a need no component covers goes to the
  owner (`needs-owner`) before it's written.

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
- The JS bundle is imported as a module through Vite, so there may be no
  global `window.bootstrap`. Components that need initialization (tooltips,
  popovers, toasts) import it in `resources/js/main.js` and are checked in a
  real browser.
