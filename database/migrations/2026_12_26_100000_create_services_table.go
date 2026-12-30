package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description")
		table.BigInteger("price")
		table.Integer("duration")
		table.String("image").Nullable()
		table.ForeignID("categories_id").References("categories_services")
		table.Boolean("is_active").Default(true)
	})
}
