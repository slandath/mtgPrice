package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/services"
)

type RefreshPrices struct{}

func (RefreshPrices) Handle(ctx context.Context) error {
	_, err := services.From(ctx).RefreshAllPrices(ctx)
	return err
}

func (RefreshPrices) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 10 * time.Minute,
	}
}
