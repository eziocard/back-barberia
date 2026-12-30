package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCalendarBlocksTable(ctx context.Context) error {
	return schema.Create(ctx, "calendar_blocks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("barber_id").References("users").CascadeOnDelete()
		table.Date("date")
		table.Time("start_hour").Nullable()
		table.Time("end_hour").Nullable()
		table.Boolean("all_day").Default(false)
	})
}
