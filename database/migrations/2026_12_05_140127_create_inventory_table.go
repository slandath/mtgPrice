package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Integer("quantity").Default(1)
		table.Decimal("current_price", 10, 2).Default("0.00")
		table.Decimal("cost", 10, 2)
		table.String("url")
		table.Timestamps()

		table.Index("user_id")
		table.Index("name")
	})
}
