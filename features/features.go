package features

import (
	"context"

	"go.laravel.com/feature"
)

var RefreshAllOpen = feature.Define("refresh_all_open", func(ctx context.Context, _ feature.Global) (bool, error) {
	return false, nil
})

var All = []feature.Definition{RefreshAllOpen}
