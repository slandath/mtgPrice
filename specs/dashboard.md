# Dashboard metrics and insights — Draft

**Status:** Draft (interview in progress)
**Date started:** 2026-12-06

## Goal

A dashboard where the user sees metrics and insights from their collection at
a glance.

## Known facts (researched, not decided)

- Data available per item: name, quantity, cost, current market price, product
  URL, created/updated timestamps. All per-user scoped.
- The old app's dashboard showed four widgets: Market Value (sum of unit
  prices), Cost Basis (sum of unit costs), Gain/Loss % (from those two sums),
  and the 5 most valuable items by unit price.
- Quirk carried over from the old app: those sums ignore `quantity` (a
  quantity-2 item counts once). The current port dashboard shows item count,
  total cost, and total value with the same quantity-ignoring sums.
- Prices refresh weekly via the scheduled job plus on-demand refresh; any
  "stale price" notion keys off item `updated_at`.

## Decisions

1. **Scope: parity-plus with visuals.** Keep the old four widgets (market
   value, cost basis, gain/loss, top items) and add a bounded set of new
   metrics. Every number gets a chart or visualization alongside it — the old
   dashboard had none, and that gap is in scope to fix.
2. **Brokerage-style, quantity-weighted, unrealized only.** All totals weight
   by quantity (value = price × quantity). The dashboard reads like a brokerage
   statement: cost basis paid, current market value, and unrealized gain/loss
   per item and overall. Realized gain/loss is explicitly out of scope — the
   app does not track sold items.

3. **Widget lineup: all four.** Summary cards (market value, cost basis,
   unrealized G/L $ and %, item count); holdings table with per-item
   unrealized G/L; top-positions visualization; gainers/losers visualization.

4. **Charts: gonum/plot, server-rendered SVG.** Rejected hand-drawn geometry
   and Grafana (a standalone platform — wrong tool for four in-app widgets).
   Verified against the package docs: `gonum/plot` renders SVG via its
   `vgsvg` backend with bar charts in `plotter`. A JS chart library is the
   fallback only if the implementation finds a gap gonum cannot cover.
5. **Single dashboard page, stacked on mobile.** Everything lives on the
   existing `/dashboard` route: summary cards, two charts side by side, then
   the holdings table. Mobile stacks vertically (cards first); the table keeps
   its responsive wrapper; SVG scales. A split into a separate insights
   section is deferred until the page outgrows one screen.

## Non-goals

- Realized gain/loss and sold-item tracking.
- JavaScript chart libraries (fallback only, see decision 4).
- New routes, backfill of price history (only current prices exist), dark
  mode, a separate insights section.

## Risks

- Gonum/plot styling must match the Bootstrap look (fonts, colors); verify
  visually, not just by build.
- Weekly refresh means "stale price" is normal, not an error — the dashboard
  must not present it as one.

## Scope contract (this interview)

- **Artifacts:** this spec file (`specs/dashboard.md`) and one GitHub issue
  linking it. No runtime code, no tests, no PRs.
- **Done means:** spec marked Final after explicit acceptance; issue filed
  with the contract; implementation is a separate, unapproved later stage.
- **Deferred:** the implementation itself, including the gonum/plot
  integration and any JS fallback, returns for its own go-ahead.
