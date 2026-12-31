# Bootstrap component pass — Final

**Status:** Final (accepted by the owner in chat, 2026-12-30, with the agent's recommended answers to the open questions)
**Source:** owner-requested review of the `bootstrap-ui` skill against the current UI (chat, 2026-12-30).
**Reconciled with `specs/inventory-ux-fixes.md`:** that spec shipped in #39 while this one was in review. Decisions 1, 6, 7 and 12, and the fetch-price half of decision 2, are done there and are kept below only so their numbers stay stable (agent decision, PR #38).

## Goal

Bring the six pages in line with the `bootstrap-ui` skill. Replace the stand-ins its component table rules out, finish the error flash that #39 started, and take hard-coded colors out of `resources/css/app.css`. No new pages, routes or data-model changes.

## Known facts (researched, not decided; checked against `main` at `fbbe4d0`)

- **Shipped in #39.**
  - The layout renders `session "error"` as a dismissible `alert-danger` with `role="alert"`, and `session "status"` as a dismissible `alert-success`, both closing through `data-bs-dismiss="alert"`.
  - `FetchPrice` flashes `error`.
  - Delete opens one shared `#deleteItemModal`, filled by a `show.bs.modal` listener in `resources/js/main.js`.
  - Failed items use a Collapse.
  - Create and edit set `aria-invalid="true"` on invalid fields.
  - Edit has a URL field.
- **Sign-in refusals still use the success flash.** `handlers/sociallogin/sociallogin.go` sends "We couldn't confirm your email address." and "This account has been banned." through `With("status", …)`, so they render green with `role="status"`.
- **Icon buttons have no visible hint.** The row's Edit, Fetch price and Delete buttons are icon-only with an `aria-label` and no tooltip. The Delete button's `data-bs-toggle` is `modal`.
- **The pending state has no spinner.** "Price refresh running" is a plain `alert-info`. The page's finished, failed and notice alerts (`inventory/index.html`) can't be dismissed.
- **Empty states are bare `<p>`.** Inventory shows "No items found for user", which a test asserts. Dashboard shows "No items yet. Add your first item."
- **Numeric columns are left-aligned.** QTY, Price and Cost aren't `text-end`, though `specs/bootstrap-styling.md` step 3 asks for numeric alignment.
- **Navbar classes are deprecated and its colors are hard-coded.**
  - The navbar uses `.navbar-dark`, which Bootstrap 5.3 deprecates in favor of `data-bs-theme="dark"`.
  - Its colors come from hex rules: `.navbar-mtg` and its links, plus `.btn-primary` hover `#064e3b`.
- **The active drawer link isn't emerald.** Drawer links carry `.text-dark`, whose `!important` beats `.nav-drawer .nav-link[aria-current='page']`. So the active link is bold but not emerald. This comes from reading the CSS; confirm it in the browser.
- **Dead CSS and nested landmarks.**
  - `#navToggle:checked ~ .nav-backdrop` matches nothing; it's left over from the CSS-only drawer.
  - `.navbar-toggler { cursor: pointer }` repeats Bootstrap's reboot.
  - The drawer nests `<nav aria-label="Site">` inside `<nav aria-label="Main">`.
- **Negative money is formatted `$-19.99`.** `formatMoney` in `bootstrap/app.go` puts the minus after the dollar sign, and `tests/feature/auth_test.go:173` asserts that.
- **JavaScript wiring.**
  - `resources/js/main.js` imports `bootstrap/dist/js/bootstrap.bundle.min.js` and holds #39's delete-modal listener.
  - `@popperjs/core` isn't a dependency. Bootstrap 5.3.9 declares it as a peer, `^2.11.8`, and its `package.json` has no `sideEffects` field.
  - Tooltips need `new Tooltip(el)`.
- **Signed-in pages can't be viewed locally.** The local `.env` has no GitHub or Discord OAuth credentials, and there is no other sign-in. For #39 the owner waived the signed-in browser check (`specs/inventory-ux-fixes.md`, option (c)). Welcome, login and the navbar drawer are public and can be viewed.

## Decisions

### Layout and flash

1. **Dismissible flash.** Shipped in #39.
2. **Error flash.** The `error` flash and `FetchPrice`'s use of it shipped in #39. Still to do: the two sign-in refusals in `sociallogin.go` move from `status` to `error`.
3. **Navbar theme.**
   - The navbar gets `data-bs-theme="dark"` and `bg-primary` in place of `.navbar-dark`.
   - The offcanvas gets `data-bs-theme="light"`. Drawer links drop `.text-dark`. The current link gets `active` alongside `aria-current="page"`.
   - `.nav-drawer` sets `--bs-navbar-color: var(--bs-body-color)`, `--bs-navbar-hover-color: var(--bs-primary)` and `--bs-navbar-active-color: var(--bs-primary)`. The dark navbar's link variables live on `.navbar` and are inherited through the light offcanvas, so the drawer has to reset them.
   - Every `.navbar-mtg` rule is deleted.
4. **Colors only through theme variables.**
   - Hex values may appear only as values of the `--bs-*` theme variables in `:root`, plus the Discord brand button (decision 18).
   - `.btn-primary` hover and active become `color-mix(in srgb, var(--bs-primary) 85%, black)`.
   - The theme variables are declared on `:root, [data-bs-theme='light']`, not on `:root` alone. Bootstrap's light-mode block re-declares `--bs-primary`, the body colors and the link color, so decision 3's light drawer would otherwise reset them to Bootstrap's defaults (agent decision, PR #40).
5. **Cleanup.** Delete the dead `#navToggle` rule and the `.navbar-toggler` cursor rule. Drop the inner `<nav aria-label="Site">` wrapper and keep its `<ul>`.

### Inventory

6. **Delete confirmation modal** (owner decision 2026-12-30: one shared modal). Shipped in #39 as `#deleteItemModal`.
7. **Failed items Collapse.** Shipped in #39.
8. **Tooltips on icon buttons.**
   - Edit, Fetch price and Delete get `data-bs-title` ("Edit", "Fetch price", "Delete"). The more specific `aria-label` stays.
   - `main.js` initializes a `Tooltip` on every `[data-bs-title]`, not on `[data-bs-toggle="tooltip"]`, because the Delete button's `data-bs-toggle` is already `modal`.
9. **Refresh alerts.**
   - "Price refresh running" gets `<span class="spinner-border spinner-border-sm me-2" aria-hidden="true"></span>` and stays non-dismissible, because it's a persistent status.
   - The finished, failed and notice alerts become `alert-dismissible fade show` with the same `btn-close` markup as the layout's flash.
10. **Empty state.** "No items found for user" becomes `<div class="alert alert-secondary" role="status">No items yet. <a href="/inventory/create" class="alert-link">Add your first item</a>.</div>`. The test's assertion is updated to match.
11. **Numeric alignment.** The QTY, Price and Cost headers and cells get `text-end`.

### Forms (create and edit)

12. **`aria-invalid`.** Shipped in #39.
13. **Cost input group.** Cost sits in `<div class="input-group has-validation">` with a `$` `.input-group-text`. Its `.invalid-feedback` stays inside the group.
14. **URL help (create and edit).** Add a `.form-text` hint, "The product page the price is read from.", with its own id. `aria-describedby` lists the help id plus the error id when there is one.

### Dashboard, login, welcome

15. **Dashboard empty state.** The empty-state `<p>` becomes the same `alert-secondary` with `role="status"` as decision 10.
16. **Gain colors and signs** (owner decision, chat 2026-12-30: keep, with the sign fixes).
    - The handler computes a tone for Unrealized gain and Return: `success` when positive, `danger` when negative, none at zero. The view adds `text-{{tone}}`. Views stay dumb: no numeric comparisons in templates.
    - Both cards always show their sign, so meaning never depends on color alone:
      - Unrealized gain uses a new `signedMoney` template helper: `+$1,234.00`, `-$1,234.00`, `$0.00`.
      - Return uses `printf "%+.2f%%"`: `+12.34%`, `-12.34%`, `+0.00%`.
    - `formatMoney` puts the minus before the dollar sign (`-$19.99`, not today's `$-19.99`). This applies everywhere `money` renders. Update the test at `tests/feature/auth_test.go:173`, which asserts the old format.
17. **Button stacks.** Login's provider buttons move from separate `<p>` tags into `<div class="vstack gap-2 align-items-start">`. Welcome's buttons go into `<div class="hstack gap-2 flex-wrap">`.
18. **Discord brand color.** `.btn-discord` keeps its hex values (`#5865f2` and `#4752c4`) as the one named brand exception to decision 4.

### Skill bookkeeping

19. **Skill updates in the same PR.**
    - Empty the `bootstrap-ui` skill's "Known stand-ins" list. Its one entry, the Failed-items `<details>`, was replaced in #39.
    - Add decision 4's hex rule and the Discord exception under its "Theme" line.
    - Rewrite its JavaScript wiring text for decision 20 (agent decision, PR #38, from CodeRabbit's review):
      - Rule 2 says the official bundle is loaded on every page. It becomes: Bootstrap's ESM entry is imported in `main.js`, with `@popperjs/core` pinned.
      - "This project" says `main.js` imports `bootstrap.bundle.min.js` and to "import what you initialize from the bundle". It becomes: `main.js` imports from `'bootstrap'`, and named imports (`Tooltip`, `Toast`, `Popover`) come from that entry. There is still no global `window.bootstrap`.
    - The skill's other review items (the component-check grep, `ui-verification` cleanup, the vendored license note) are a separate PR and not part of this spec.

### JavaScript wiring

20. **Import Bootstrap through its ESM entry** (owner decision 2026-12-30).
    - Follow Bootstrap's Vite guide. Add `@popperjs/core` at an exact `2.11.8` pin, which matches Bootstrap 5.3.9's peer dependency `^2.11.8`.
    - Replace the bundle import in `resources/js/main.js` with `import { Tooltip } from 'bootstrap'`. Keep #39's delete-modal listener as it is.
    - Importing the ESM entry runs every component's data-attribute setup, and Bootstrap's `package.json` declares no `sideEffects`, so the bundler keeps them. Collapse, modal, offcanvas and dismiss keep working with no other imports.
    - The browser check covers only the drawer (offcanvas) on the public pages. Modal and Collapse sit on signed-in pages, so they aren't browser-checked until a local sign-in exists. For them, the evidence is that the same entry module registers every component, plus feature tests on their markup. The implementation PR says so in its "Not verified" section (agent decision, PR #38, from CodeRabbit's review).
    - Rejected: named imports from the UMD bundle. They depend on how Vite converts the bundle.

## Out of scope

- **Tooltips on truncated item names.** The name `<span>` isn't focusable, so a tooltip would need `tabindex` and add a tab stop to every row. `title` stays.
- **Client-side validation** (`required`, `type="url"`, `:user-invalid`). Server validation stays the single source of truth.
- **Layout changes.** No row-actions dropdown at phone width, and no change to the dashboard's five-card grid.
- **The rest of the skill review.** It's covered by decision 19's separate PR.

## Steps

1. Layout, flash and CSS (decisions 2–5).
2. JavaScript wiring and inventory (decisions 20, 8–11).
3. Forms (decisions 13–14).
4. Dashboard, login and welcome (decisions 15–18).
5. Skill bookkeeping (decision 19).

## Acceptance

- **Feature tests:**
  - A banned or unconfirmed sign-in renders `alert-danger` with `role="alert"`.
  - The index renders `data-bs-title` on the three row buttons, the spinner in the running alert, dismissible refresh alerts, `text-end` numeric cells and the new empty state.
  - The create and edit forms render the `$` input group and the URL help linked by `aria-describedby`.
  - The dashboard renders a positive gain as `+$…` with `text-success`, a negative one as `-$…` with `text-danger`, and zero with no tone. `money` renders negatives as `-$…`.
- **Browser check, public pages** (agent decision, PR #38). On welcome and login, at desktop and ~390px:
  - The navbar is emerald.
  - The drawer opens after the `main.js` import change, with no console errors.
  - Its links are dark on light and the active link is emerald.
  - The login buttons stack.
- **Browser check, signed-in pages:** tooltips on hover and keyboard focus, the spinner, dismissible refresh alerts, the form input group, and the dashboard tones. These follow the owner's answer for #39 (feature tests only) unless a local sign-in exists by the time this is built (agent decision, PR #38).
- **Component check:** the `bootstrap-ui` component check runs on the diff. The PR body has its **Bootstrap components** section, and every new script line is explained there.
- **Local checks:** `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check` and `npm run check` pass.

## Scope contract

- **Artifacts:** the implementation PR covers templates, `app.css`, `main.js`, `package.json`, `bootstrap/app.go`, the handlers named above, feature tests, and the `bootstrap-ui` skill edits in decision 19.
- **Done means:** every Acceptance item passes and the PR's `Deploy verified:` record is posted.
