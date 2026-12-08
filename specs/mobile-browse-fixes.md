# Mobile browse fixes — Final

**Status:** Final (accepted 2026-12-08)
**Source:** phone browse notes — 6 items

## Goal

Fix the six phone-browse findings: number formatting, missing Star Trek prices /
Dec 7 sweep check, nav order, home route, dashboard holdings removal, inventory
pagination color.

## Known facts (researched, not decided)

- Money renders via `money` in [app.go](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/bootstrap/app.go:48): `"$" + price.String()` — no commas, no fixed decimals. Used in [dashboard index](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/dashboard/index.html:16) (`MarketValue`, `CostBasis`, `Gain`, per-holding `Cost/Value/Gain`) and [inventory index](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/inventory/index.html:28) (`CurrentPrice`, `Cost`).
- Nav order in [layout.html](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/layout.html:26): Inventory link first, Dashboard second, inside the offcanvas drawer.
- Home route `/` in [web.go](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/routes/web.go:19) renders `welcome.Show` for everyone; `/dashboard` requires auth. [welcome.html](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/welcome.html:8) is the public landing page.
- Dashboard holdings table in [dashboard index](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/dashboard/index.html:49): full table plus `Top positions` / `Gainers` / `Losers` charts above it (charts built from the same holdings in [dashboard.go](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/handlers/dashboard/dashboard.go:32)).
- Pagination markup in [inventory index](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/views/inventory/index.html:51) is stock Bootstrap `pagination` / `page-link`; theme override in [app.css](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/resources/css/app.css:4) sets `--bs-primary: #065f46` and `.btn-primary`, but has no explicit `--bs-pagination-*` overrides.
- Price refresh: [schedule.go](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/commands/schedule.go:12) says `Weekly()` for `RefreshPrices`; [RAILWAY.md](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/RAILWAY.md:1) says scheduler dispatches hourly (`0 * * * *`) and worker runs `queue:work`. These two cadences disagree, which matters for the "Dec 7 sweep didn't run" question.
- Missing prices show as blank/zero via the same `money` helper; `FetchPrice` failure path redirects with "Could not fetch price" (see [inventory.go](/Users/tomslanda/Projects/repos/mtgPrice-laravel-go/handlers/inventory/inventory.go:189)).

## Decisions (Final)

1. Thousand separators — SETTLED: US dollars with commas and 2 decimals everywhere (e.g. `$23,957.00`), applied to every `money` call site on dashboard + inventory.
2. Missing Star Trek prices + Dec 7 sweep verification — PARTLY SETTLED: affected items named as `Star Trek Scene Box Divergent Timelines` and `Star Trek Scene Box Enterprise-Q`; cadence SETTLED as weekly (so `Weekly()` stands, RAILWAY.md hourly wording is the doc bug). Dec 7 forensics SETTLED: skip log dive; next weekly sweep + new failure banner is the verification, user watches banner and reports failures.
2b. Scrape-failure notifications — SETTLED: in-app admin signal (flash `Updated X, failed Y: <names>` after a run + last-run failed names kept visible on inventory page for admins).
3. Nav order — SETTLED: alphabetical page links everywhere (Dashboard above Inventory) — applies to drawer in `layout.html` and button order on `welcome.html`; Log out stays pinned in its sensible spot outside the alpha sort. General rule going forward: nav/panel page links sort alphabetically, logout excluded.
4. Home route — SETTLED: `/` keeps rendering welcome for guests; logged-in visits to `/` redirect to `/dashboard` (post-login already lands there via `RedirectIntended`). Welcome page stays as the public landing.
5. Dashboard holdings removal — SETTLED: remove the `Holdings` table section only; keep summary cards + all three charts. Inventory tab owns the full list; no duplicate table on two pages.
6. Pagination color — SETTLED: theme full pagination states via Bootstrap variables to emerald `#065f46` (active, link, hover, focus, disabled) so it matches navbar + Add item button. CSS rule going forward SETTLED: color changes only through Bootstrap theme variables (`--bs-primary` family); no `!important`, no ad hoc/handwritten color overrides.

## Risks

- Railway log access may need user action if deploy logs are not reachable from here.
- Changing `/` affects the public welcome/landing page; deep links and auth redirects need a defined target.
- Removing the holdings table while keeping quantity-weighted charts changes what "dashboard without holdings" means.

## Scope contract (this grill)

- **Artifacts:** this spec file only. No runtime code, no tests, no PRs.
- **Done means:** decisions above all settled and marked Final after explicit acceptance.
- **Deferred:** implementation of all six fixes returns for its own go-ahead.
