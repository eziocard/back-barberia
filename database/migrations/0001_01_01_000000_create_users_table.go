package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("first_name")
		table.String("second_name").Nullable()
		table.String("first_last_name")
		table.String("second_last_name").Nullable()
		table.String("contact")
		table.String("username").Unique()
		table.Boolean("is_active").Default(true)
		table.Boolean("is_admin").Default(false)
		table.String("password")
		table.RememberToken()
		table.String("api_token").Nullable().Unique()
		table.Timestamps()
	})
}
