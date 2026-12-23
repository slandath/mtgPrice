# Price refresh reporting fixes — Final

**Status:** Final (accepted 2026-12-22, from the request "Fix the issues in #26")
**Source:** issue #26, from CodeRabbit's review of #20

## Known facts

- The inventory page and `RefreshAll` treat a report as a run's result when its `FinishedAt` isn't before the pending marker's `StartedAt`. An older run that finishes during a newer one passes that check (`handlers/inventory/inventory.go`).
- When `RefreshAllPrices` errors on every try, `RefreshPrices.Handle` writes no report, and the job has no `Failed` method. The page shows "Price refresh running" until the pending marker expires after an hour.
- When a fetch succeeds but `model.Save` fails, `RefreshAllPrices` increments `Failed` without naming the item.
- The framework calls a job's `Failed(ctx, err)` method once the job fails for good, and stores a job's exported fields as JSON (framework `docs/queues.md`).

## Decisions

1. **Run identity.** `RefreshAll` gives each refresh a ULID `RunID`, stores it in the pending marker, and dispatches `RefreshPrices{RunID: ...}`. The job copies the ID into its report. The page and `RefreshAll` match a report to the pending run by `RunID` only. Scheduled runs have an empty `RunID` and never match a pending run. Unique jobs are out of scope.
2. **Final failure.** `RefreshPrices.Failed` stores a `RefreshFailure{RunID, FailedAt}` under its own cache key. It doesn't write to the report key, so the stale check in `commands/schedule.go` keeps treating prices as stale and the next tick retries. When the failure matches the pending run, the page shows a danger alert, "Price refresh failed. The worker logs have the error.", and clears the pending marker. The alert doesn't show the raw error.
3. **Save failures.** When `model.Save` fails, the item's name is added to `FailedNames` as well.

## Acceptance

- A report from another run leaves the page showing "Price refresh running" and keeps the pending marker. A report from the pending run shows the finished notice once.
- After `Failed` runs for the pending run, the page shows the failure alert once, and `PricesAreStale` is still true.
- A save failure appears in the report's failed names.
- `ui-verification`: the inventory page with the failure alert is viewed at desktop and ~390px widths.
- `gofmt`, `go vet ./...` and `go test ./...` pass.
