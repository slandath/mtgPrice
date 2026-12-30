# Inventory UX fixes — Final

**Status:** Final (accepted 2026-12-30, owner: "The spec is accepted, please ship it."; requested the same day as "Write a spec for 1-6" of the Bootstrap UI audit)
**Source:** the `bootstrap-ui` skill audit of 2026-12-30, items 1–6.

## Goal

Every inventory action tells the user what happened. A destructive action asks first. Status messages and the failed-items list use Bootstrap components instead of a page reload and a native `<details>`. A broken product URL can be fixed after the item is created.

## Known facts

- `FetchPrice` redirects with `WithError("url", "Could not fetch price.")` when the scrape finds no price (`handlers/inventory/inventory.go:260`). `inventory/index.html` never renders a `url` error, so the failure is invisible. `TestFetchPriceHandlesUnfetchableURL` checks only the redirect and the unchanged price.
- `Store`, `Update` and `Destroy` redirect to `/inventory` without flashing anything (`inventory.go:197, 233, 246`). Only `FetchPrice` and `RefreshAll` flash a `status`.
- The trash button submits the delete form straight away, with no confirmation (`inventory/index.html:55-59`).
- The layout renders `session "status"` as a success alert. Its close button is a `GET` form that reloads the page (`layout.html:44-51`).
- The refresh notice lists failed items in a native `<details>` (`inventory/index.html:28`). The `bootstrap-ui` skill lists this as a known stand-in to replace with a Collapse.
- `UpdateInventory` has no `URL` field and `inventory/edit.html` has no URL input, so an item's URL can't change after creation. `StoreInventory` validates the URL with `rule.Required, rule.URL`.
- The framework flashes a value for the next request with `web.Redirect(...).With(key, value)`, and a view reads it with `session "<key>"` (framework `docs/responses.md`, "Redirecting with flashed session data").
- The Bootstrap bundle is loaded on every page through `resources/js/main.js`, so the Modal, Collapse and Alert data APIs work without extra setup. `main.js` imports the bundle as a module, so there is no global `window.bootstrap`.
- Bootstrap's own (`$primary`-derived) blues remain on form focus rings. This is out of scope here (audit item 21).

## Decisions

1. **Failed fetch is shown.** `FetchPrice` flashes `error` instead of a field error: `Couldn't fetch a price for <name>. Check its URL.` The layout renders `session "error"` as a dismissible danger Alert (`role="alert"`) above the page content, next to the status alert. A scrape error (the `web.Fail` path) is unchanged.
2. **Delete asks first.** The trash button becomes `type="button"` with `data-bs-toggle="modal" data-bs-target="#deleteItemModal"` and carries the item's name and delete URL in `data-*` attributes. One shared Modal on the inventory page has `data-bs-backdrop="static"`, a title naming the item, a Cancel button and a danger "Delete" submit button inside the `DELETE` form. A few lines in `resources/js/main.js` follow Bootstrap's documented "Varying modal content" pattern: on `show.bs.modal`, read `event.relatedTarget` and set the form's `action` and the item name. This is the documented initialization the skill allows (rule 2), so it needs no other JavaScript or owner sign-off. Without JavaScript the trash button does nothing; the bundle is required on every page already.
3. **Actions confirm.** `Store` flashes `status` `Added <name>.`, `Update` flashes `Saved <name>.`, and `Destroy` flashes `Deleted <name>.`. They reuse the layout's existing status alert; no Toast.
4. **Dismissing is client-side.** The status alert (and the new error alert) use `alert-dismissible fade show` with a `btn-close` that has `data-bs-dismiss="alert"` and `aria-label="Close"`. The `GET` form is removed. Flash data is already gone on the next request, so nothing server-side changes.
5. **Failed items use a Collapse.** The `<details>` becomes a `btn btn-link alert-link p-0` toggle, "Failed items (N)", with `data-bs-toggle="collapse"`, `aria-expanded="false"` and `aria-controls="failedItems"`, and a `.collapse` region `#failedItems` holding the same list. It starts collapsed, as the `<details>` did.
6. **The URL can be edited.** `UpdateInventory` gains `URL validation.Sometimes[string]` with `rule.Required, rule.URL`, and `inventory/edit.html` gains the URL input, with the same markup and error pattern as the create form. Changing the URL leaves `CurrentPrice` as it is. The user fetches again from the inventory row. No automatic scrape on save. Saves write only the columns they change: `Update` writes the submitted fields, and `FetchPrice` and `RefreshAllPrices` write only `current_price` with `model.Update`. This stops a refresh that runs during an edit from writing the old URL (or name, quantity or cost) back. (agent decision, PR #39, from CodeRabbit's review)

## Open questions (owner)

The spec was accepted with these unanswered, and the proposed wording applies. **Screenshots — answered (owner, 2026-12-30): option (c).** Option (a) turned out not to work: the local `.env` has no GitHub or Discord OAuth credentials, so nobody can sign in locally. This spec ships on feature tests, and the browser check in Acceptance is waived.

- **Screenshots.** `ui-verification` needs signed-in pages, but the only seeded user (`Test User`, `database/seeders/seeders.go`) can't sign in: login is GitHub/Discord OAuth only, with no password or dev login. Agents can't sign in as the owner. Options:
  - (a) The owner signs in once in the shared preview browser, and the agent takes the screenshots there.
  - (b) A local-only dev login, which is a new route and needs its own approval.
  - (c) Accept feature tests only for this spec.
  The agent's recommendation is (a).
- **Message wording.** The texts in decisions 1 and 3 are proposals. Change them before accepting if you want different wording.

## Acceptance

- `TestFetchPriceHandlesUnfetchableURL` also asserts `AssertSessionHas("error", "Couldn't fetch a price for <name>. Check its URL.")`. A layout test shows the flashed error inside a `.alert-danger` with `role="alert"`.
- `Store`, `Update` and `Destroy` tests assert their `status` flash.
- The inventory page renders one `#deleteItemModal` with a static backdrop, and each row's trash button targets it with that row's name and delete URL. `DELETE /inventory/{item}` still deletes, and its existing tests pass.
- The page no longer contains `<details>` or the `GET` dismiss form.
- Updating with a valid URL saves it. An invalid URL fails validation, keeps the old URL, and shows the error on the edit form.
- Browser check (waived by the owner, option (c)): the modal opens with the right item name and deletes only that item, Cancel and Escape leave it, the failed-items Collapse toggles, and both alerts dismiss without a reload.
- `bootstrap-ui` component check run and its **Bootstrap components** list in the PR body.
- `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check` and `npm run check` pass.

## Out of scope

Audit items 7–25: the navbar, tooltips, loading states, breadcrumbs, empty states, dashboard and form polish, theme cleanup, dark mode and search.
