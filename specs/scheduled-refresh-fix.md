# Scheduled price refresh fix — Final

**Status:** Final (accepted 2026-12-22)
**Source:** weekly TCGplayer refresh not running; items stale for over a week

## Known facts

- `commands/schedule.go` scheduled `RefreshPrices` with `Weekly()`, which is due only in the single minute Sunday 00:00 UTC.
- Railway runs `schedule:run` as an hourly cron (`0 * * * *`), but the containers start 1–5 minutes late. The Sunday 2026-12-20 tick ran at 00:01:22 UTC and logged "No scheduled tasks are due." The worker logged no jobs in 14 days. Dec 7 had the same failure (see `specs/mobile-browse-fixes.md` decision 2).
- The scheduler doesn't catch up on missed minutes (framework `docs/scheduling.md`). Railway cron can't run every minute.
- The TCGplayer pricepoints API still answers normally, so the scrape itself isn't the cause.

## Decision

Run the refresh when prices are stale, not at a fixed minute. Each scheduler tick queues `RefreshPrices` if the last finished refresh report (`services.RefreshReportKey`) is missing or at least 7 days old. Manual refresh-all runs write the same report, so they reset the clock. A run where every item's fetch errored (TCGplayer unreachable) doesn't reset the clock: prices stay stale and the next tick retries. Items that only lack a Normal price don't count as errors. Railway config stays as it is.

## Acceptance

- `commands.PricesAreStale` returns true with no report, true with a report 7+ days old, and false with a newer report. Feature tests cover all three.
- After a refresh where every fetch errored, `PricesAreStale` returns true. After a refresh where items only lack a Normal price, it returns false. Feature tests cover both.
- `RAILWAY.md` describes the stale-check cadence.
- `go test ./...` and `go vet ./...` pass.
