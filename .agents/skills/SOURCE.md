# Vendored Bootstrap skills: where they came from

`bootstrap-components/` and `bootstrap-forms/` are third-party reference skills. They were copied unmodified, then patched locally (see "Local patches" below). They are background material: the `bootstrap-ui` skill sets this repo's rules and wins on any conflict.

- **Author:** `sjnims`, from the `bootstrap-expert` Claude Code plugin (Bootstrap 5.3.8, nine skills). Upstream was `https://github.com/sjnims/bootstrap-expert`, MIT-licensed according to its repository metadata. That repository no longer exists (404 as of 2026-12-30), so its LICENSE file couldn't be re-read.
- **Copied from:** the unmodified mirror in `Xceptance/posters-demo-store` at commit `03716034a8f46110d1b43406100fed59ebda3ea5`, path `.agents/skills/bootstrap-components/` and `.agents/skills/bootstrap-forms/`.
- **Retrieved:** 2026-12-30, owner-requested. The content was reviewed before vendoring: Bootstrap demo markup, no install steps or agent instructions beyond the skill text.
- **Why not the official skills:** the Bootstrap team's own skills (`twbs/bootstrap`, `skills/`) target Bootstrap 6 and cover authoring Bootstrap itself (Sass token maps, plugin TypeScript), not building pages with 5.3.

Notes for use:

- The example files load Bootstrap 5.3.8 from jsDelivr with `<script>`/`<link>` tags. Never copy those tags into this app. The layout already loads Bootstrap (see `bootstrap-ui`, "This project").
- Placeholder images point at `via.placeholder.com`. Don't ship those either.
- To refresh or drop these copies, replace or delete both folders together and update this file. A refresh from upstream drops the local patches below, so re-apply them.

## Local patches

Applied 2026-12-30 in PR #35, owner-approved, from CodeRabbit's review of the first vendored copy. These are fixes, not style changes:

- **Accessibility:** accessible names for icon-only buttons, close buttons, menus, switches, selects, pagination links, progress bars and ratings; `aria-labelledby` on modals; `aria-expanded`/`aria-controls` on accordion headers; `aria-current` on a breadcrumb; labels for readonly and page-jump inputs; feedback messages tied to their controls with `aria-describedby`; `aria-invalid` kept in sync on every validation pass; a keyboard-reachable tooltip hint replaced with visible help text; disabled link examples without `href`.
- **Wrong behavior:** the validation examples now show radio and floating-label feedback, clear state on reset, check that the password confirmation matches, and stop leaving stale `.is-valid` on cleared fields. The alert auto-dismiss no longer throws after a manual dismiss. The sticky navbar demo is sticky again. The article skeleton's image placeholder has a width.
- **Wrong claims:** `.nav-fill` vs `.nav-justified`; the stacked progress example uses `.progress-stacked`; the carousel and close-button CSS variable tables list only the variables Bootstrap 5.3 actually reads; the static offcanvas closes on Escape; placeholder animations and scrollspy smooth scrolling don't honor `prefers-reduced-motion` on their own; the custom validation approach has no native fallback under `novalidate`.
