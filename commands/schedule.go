package commands

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/schedule"

	"app/jobs"
	"app/services"
)

const RefreshInterval = 7 * 24 * time.Hour

// Railway's hourly cron starts minutes late, so a fixed-minute frequency like
// Weekly() is never due when the tick lands. Checking staleness on every tick
// also catches up after missed ticks or downtime.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.RefreshPrices{}).When(PricesAreStale)
}

func PricesAreStale(ctx context.Context) (bool, error) {
	report, ok, err := cache.Get[services.RefreshReport](ctx, services.RefreshReportKey)
	if err != nil {
		return false, err
	}

	if !ok || report.FetchesAllErrored() {
		return true, nil
	}

	return date.Now(ctx).Sub(report.FinishedAt) >= RefreshInterval, nil
}
