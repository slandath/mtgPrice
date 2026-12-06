package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleFieldsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("user")
		table.Boolean("banned").Default(false)
		table.String("ban_reason").Nullable()
		table.Timestamp("ban_expires").Nullable()
	})
}
