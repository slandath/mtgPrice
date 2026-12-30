# Bootstrap component pass — Final

**Status:** Final (accepted by the owner in chat, 2026-12-30, with the agent's recommended answers to the open questions)
**Source:** owner-requested review of the `bootstrap-ui` skill against the current UI (chat, 2026-12-30).

## Goal

Bring the six pages in line with the `bootstrap-ui` skill. Replace the stand-ins its component table rules out, fix two flash-message bugs found along the way, and take hard-coded colors out of `resources/css/app.css`. No new pages, routes or data-model changes.

## Known facts (researched, not decided)

- **Flash dismiss reloads the page.** `layout.html` renders `session "status"` as `alert-success`. Its close button submits a `GET` form to the current URL. That costs a full reload, and on `/inventory` the reload also consumes any show-once refresh notice.
- **Errors use the success flash.** `handlers/sociallogin/sociallogin.go` sends "We couldn't confirm your email address." and "This account has been banned." through `With("status", …)`, so they render green with `role="status"`.
- **Fetch-price failures are invisible.** `FetchPrice` redirects with `WithError("url", "Could not fetch price.")`, but `inventory/index.html` never renders `error "url"`, so the user sees nothing.
- **Delete has no confirmation.** Each row's Delete is a one-click `POST`/`DELETE` form. `Destroy` redirects without a flash.
- **Failed items use `<details>`.** The refresh notice lists them in a `<details>`. This is the one stand-in the skill already lists. Feature tests assert `Failed items (1)` and `Failed items (6)`.
- **Icon buttons have no visible hint.** The row's Edit, Fetch price and Delete buttons are icon-only with an `aria-label` and no tooltip.
- **The pending state has no spinner.** "Price refresh running" is a plain `alert-info`. The finished, failed and notice alerts can't be dismissed.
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
- **Form errors lack `aria-invalid`.** Create and edit mark invalid fields with `.is-invalid` and `aria-describedby`, but not `aria-invalid`.
- **JavaScript wiring.**
  - `resources/js/main.js` only does `import 'bootstrap/dist/js/bootstrap.bundle.min.js'`.
  - `@popperjs/core` isn't a dependency.
  - Data-attribute components (collapse, modal, dismiss) need no initialization. Tooltips need `new Tooltip(el)`.

## Decisions

### Layout and flash

1. **Dismissible flash.** The `status` alert becomes `.alert-dismissible fade show` with `<button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Dismiss notification">`. The `GET` form goes.
2. **Error flash.** A new `error` session key renders as a dismissible `alert-danger` with `role="alert"`, next to `status`.
   - The two sign-in refusals in `sociallogin.go` move to it.
   - `FetchPrice`'s failure becomes `With("error", "Could not fetch a price for <name>.")`, so it shows on `/inventory`.
3. **Navbar theme.**
   - The navbar gets `data-bs-theme="dark"` and `bg-primary` in place of `.navbar-dark`.
   - The offcanvas gets `data-bs-theme="light"`. Drawer links drop `.text-dark`. The current link gets `active` alongside `aria-current="page"`.
   - `.nav-drawer` sets `--bs-navbar-color: var(--bs-body-color)`, `--bs-navbar-hover-color: var(--bs-primary)` and `--bs-navbar-active-color: var(--bs-primary)`. The dark navbar's link variables live on `.navbar` and are inherited through the light offcanvas, so the drawer has to reset them.
   - Every `.navbar-mtg` rule is deleted.
4. **Colors only through theme variables.**
   - Hex values may appear only as values of the `--bs-*` theme variables in `:root`, plus the Discord brand button (decision 18).
   - `.btn-primary` hover and active become `color-mix(in srgb, var(--bs-primary) 85%, black)`.
5. **Cleanup.** Delete the dead `#navToggle` rule and the `.navbar-toggler` cursor rule. Drop the inner `<nav aria-label="Site">` wrapper and keep its `<ul>`.

### Inventory

6. **Delete confirmation modal** (owner decision 2026-12-30: one shared modal).
   - One shared modal in `inventory/index.html`: `data-bs-backdrop="static"`, `aria-labelledby` on its title, a body naming the item, and a footer with Cancel plus the `POST`/`DELETE` form (`csrfField`, `methodField "DELETE"`).
   - Each row's Delete becomes `type="button"` with `data-bs-toggle="modal"`, `data-bs-target="#deleteItem"`, `data-item-name` and `data-delete-url`.
   - A `show.bs.modal` listener in `main.js` fills in the name and the form action from `relatedTarget`. This is Bootstrap's documented "Varying modal content" pattern, guarded so it runs only when the modal exists.
7. **Failed items Collapse.**
   - The `<details>` becomes a `btn btn-link p-0 align-baseline` toggle, labeled `Failed items (N)`, with `data-bs-toggle="collapse"`, `aria-expanded="false"` and `aria-controls="failedItems"`.
   - It opens `<div class="collapse" id="failedItems">` around the existing list. The tests' `Failed items (N)` strings still match.
8. **Tooltips on icon buttons.**
   - Edit, Fetch price and Delete get `data-bs-title` ("Edit", "Fetch price", "Delete"). The more specific `aria-label` stays.
   - `main.js` initializes a `Tooltip` on every `[data-bs-title]`, not on `[data-bs-toggle="tooltip"]`, because the Delete button's `data-bs-toggle` is already `modal`.
9. **Refresh alerts.**
   - "Price refresh running" gets `<span class="spinner-border spinner-border-sm me-2" aria-hidden="true"></span>` and stays non-dismissible, because it's a persistent status.
   - The finished, failed and notice alerts become dismissible as in decision 1.
10. **Empty state.** "No items found for user" becomes `<div class="alert alert-secondary" role="status">No items yet. <a href="/inventory/create" class="alert-link">Add your first item</a>.</div>`. The test's assertion is updated to match.
11. **Numeric alignment.** The QTY, Price and Cost headers and cells get `text-end`.

### Forms (create and edit)

12. **`aria-invalid`.** Invalid inputs get `aria-invalid="true"` alongside `.is-invalid`.
13. **Cost input group.** Cost sits in `<div class="input-group has-validation">` with a `$` `.input-group-text`. Its `.invalid-feedback` stays inside the group.
14. **URL help (create only).** Add a `.form-text` hint, "The product page the price is read from.", with its own id. `aria-describedby` lists the help id plus the error id when there is one.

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

### JavaScript wiring

20. **Import Bootstrap through its ESM entry** (owner decision 2026-12-30).
    - Follow Bootstrap's Vite guide. Add `@popperjs/core` at an exact `2.11.8` pin, which matches Bootstrap 5.3.9's peer dependency `^2.11.8`.
    - Replace the bundle import in `resources/js/main.js` with `import { Tooltip } from 'bootstrap'`.
    - Importing the ESM entry runs every component's data-attribute setup, and Bootstrap's `package.json` declares no `sideEffects`, so the bundler keeps them. Collapse, modal and dismiss keep working with no other imports. A browser check confirms this (Acceptance).
    - Rejected: named imports from the UMD bundle. They depend on how Vite converts the bundle.

### Skill bookkeeping

19. **Skill updates in the same PR.**
    - Empty the `bootstrap-ui` skill's "Known stand-ins" list.
    - Add decision 4's hex rule and the Discord exception under its "Theme" line.
    - The skill's other review items (the component-check grep, `ui-verification` cleanup, the vendored license note) are a separate PR and not part of this spec.

## Out of scope

- **Tooltips on truncated item names.** The name `<span>` isn't focusable, so a tooltip would need `tabindex` and add a tab stop to every row. `title` stays.
- **Client-side validation** (`required`, `type="url"`, `:user-invalid`). Server validation stays the single source of truth.
- **Layout changes.** No row-actions dropdown at phone width, and no change to the dashboard's five-card grid.
- **The rest of the skill review.** It's covered by decision 19's separate PR.

## Steps

1. Layout, flash and CSS (decisions 1–5).
2. JavaScript wiring and inventory (decisions 20, 6–11).
3. Forms (decisions 12–14).
4. Dashboard, login and welcome (decisions 15–18).
5. Skill bookkeeping (decision 19).

## Acceptance

- **Feature tests:**
  - A banned or unconfirmed sign-in renders `alert-danger` with `role="alert"`.
  - A failed fetch-price shows its danger alert on `/inventory`.
  - The index renders the failed-items Collapse (`data-bs-toggle="collapse"` and `Failed items (N)`), the delete modal (`data-bs-backdrop="static"`), and the new empty state.
  - Invalid form fields carry `aria-invalid="true"`.
  - The dashboard renders a positive gain as `+$…` with `text-success`, a negative one as `-$…` with `text-danger`, and zero with no tone. `money` renders negatives as `-$…`.
- **Browser check:**
  - Collapse, modal and alert dismiss work through their data attributes after the `main.js` import change, with no console errors.
  - Dismissing a flash closes it with no request.
  - The delete modal names the clicked item and deletes that item, and clicking the backdrop doesn't close it.
  - Tooltips appear on hover and on keyboard focus.
  - The Collapse toggles and flips `aria-expanded`.
  - The active drawer link is emerald.
- **Component check:** the `bootstrap-ui` component check runs on the diff. The PR body has its **Bootstrap components** section, and every new script line is explained there.
- **`ui-verification`:** every page is viewed at desktop and ~390px widths, since the layout changes.
- **Local checks:** `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check` and `npm run check` pass.

## Scope contract

- **Artifacts:** the implementation PR covers templates, `app.css`, `main.js`, `package.json`, the handlers named above, feature tests, and the `bootstrap-ui` skill edits in decision 19.
- **Done means:** every Acceptance item passes and the PR's `Deploy verified:` record is posted.
