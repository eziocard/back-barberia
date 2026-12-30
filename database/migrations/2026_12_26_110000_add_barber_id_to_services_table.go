package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBarberIDToServicesTable(ctx context.Context) error {
	return schema.Alter(ctx, "services", func(table *schema.Blueprint) {
		table.ForeignID("barber_id").Nullable().References("users").NullOnDelete()
	})
}
