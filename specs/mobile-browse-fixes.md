# Mobile browse fixes — Final

**Status:** Final (accepted 2026-12-08)
**Source:** phone browse notes — 6 items

## Goal

Fix the six phone-browse findings: number formatting, missing Star Trek prices /
Dec 7 sweep check, nav order, home route, dashboard holdings removal, inventory
pagination color.

## Known facts (researched, not decided)

- Money renders via `money` in `bootstrap/app.go`: `"$" + price.String()` — no commas, no fixed decimals. Used in `resources/views/dashboard/index.html` (`MarketValue`, `CostBasis`, `Gain`, per-holding `Cost/Value/Gain`) and `resources/views/inventory/index.html` (`CurrentPrice`, `Cost`).
- Nav order in `resources/views/layout.html`: Inventory link first, Dashboard second, inside the offcanvas drawer.
- Home route `/` in `routes/web.go` renders `welcome.Show` for everyone; `/dashboard` requires auth. `resources/views/welcome.html` is the public landing page.
- Dashboard holdings table in `resources/views/dashboard/index.html`: full table plus `Top positions` / `Gainers` / `Losers` charts above it (charts built from the same holdings in `handlers/dashboard/dashboard.go`).
- Pagination markup in `resources/views/inventory/index.html` is stock Bootstrap `pagination` / `page-link`; theme override in `resources/css/app.css` sets `--bs-primary: #065f46` and `.btn-primary`, but has no explicit `--bs-pagination-*` overrides.
- Price refresh: `commands/schedule.go` says `Weekly()` for `RefreshPrices`; `RAILWAY.md` says scheduler dispatches hourly (`0 * * * *`) and worker runs `queue:work`. These two cadences disagree, which matters for the "Dec 7 sweep didn't run" question.
- Missing prices show as blank/zero via the same `money` helper; `FetchPrice` failure path redirects with "Could not fetch price" (see `handlers/inventory/inventory.go`).

## Decisions (Final)

1. Thousand separators — SETTLED: US dollars with commas and 2 decimals everywhere (e.g. `$23,957.00`), applied to every `money` call site on dashboard + inventory.
2. Missing Star Trek prices + Dec 7 sweep verification — PARTLY SETTLED: affected items named as `Star Trek Scene Box Divergent Timelines` and `Star Trek Scene Box Enterprise-Q`; cadence SETTLED as weekly (so `Weekly()` stands, RAILWAY.md hourly wording is the doc bug). Dec 7 forensics SETTLED: skip log dive; next weekly sweep + new failure banner is the verification, user watches banner and reports failures.
2b. Scrape-failure notifications — SETTLED: in-app admin signal (flash `Updated X, failed Y: <names>` after a run + last-run failed names kept visible on inventory page for admins).
3. Nav order — SETTLED: alphabetical page links everywhere (Dashboard above Inventory) — applies to drawer in `layout.html` and button order on `welcome.html`; Log out stays pinned in its sensible spot outside the alpha sort. General rule going forward: nav/panel page links sort alphabetically, logout excluded.
4. Home route — SETTLED: `/` keeps rendering welcome for guests; logged-in visits to `/` redirect to `/dashboard` (post-login already lands there via `RedirectIntended`). Welcome page stays as the public landing.
5. Dashboard holdings removal — SETTLED: remove the `Holdings` table section only; keep summary cards + all three charts. Inventory tab owns the full list; no duplicate table on two pages. Supersedes `specs/dashboard.md` decision 3 (holdings table) on this point.
6. Pagination color — SETTLED: theme full pagination states via Bootstrap variables to emerald `#065f46` (active, link, hover, focus, disabled) so it matches navbar + Add item button. CSS rule going forward SETTLED: color changes only through Bootstrap theme variables (`--bs-primary` family); no `!important`, no ad hoc/handwritten color overrides.

## Risks

- Railway log access may need user action if deploy logs are not reachable from here.
- Changing `/` affects the public welcome/landing page; deep links and auth redirects need a defined target.
- Removing the holdings table while keeping quantity-weighted charts changes what "dashboard without holdings" means.

## Scope contract (this grill)

- **Artifacts:** this spec file only. No runtime code, no tests, no PRs.
- **Done means:** decisions above all settled and marked Final after explicit acceptance.
- **Deferred:** implementation of all six fixes returns for its own go-ahead.
