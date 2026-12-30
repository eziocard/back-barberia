package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories_services", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description")
		table.Boolean("is_active")
	})
}
