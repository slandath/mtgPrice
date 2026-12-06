package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func alterInventoryUrlToText(ctx context.Context) error {
	return schema.Alter(ctx, "inventory", func(table *schema.Blueprint) {
		table.Text("url").Change()
	})
}
