package jobs

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/queue"

	"app/services"
)

type RefreshPrices struct{}

func (RefreshPrices) Handle(ctx context.Context) error {
	summary, err := services.From(ctx).RefreshAllPrices(ctx)
	if err != nil {
		return err
	}

	return cache.Put(ctx, services.RefreshReportKey, services.RefreshReport{
		Updated:     summary.Updated,
		Failed:      summary.Failed,
		Errored:     summary.Errored,
		Total:       summary.Total,
		FailedNames: summary.FailedNames,
		FinishedAt:  date.Now(ctx),
	}, services.RefreshReportTTL)
}

func (RefreshPrices) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 10 * time.Minute,
	}
}
