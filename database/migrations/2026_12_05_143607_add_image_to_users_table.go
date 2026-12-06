package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImageToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("image").Nullable()
	})
}
