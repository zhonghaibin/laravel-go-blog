package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addUserAdminVersion(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.BigInteger("admin_version").Default(1)
	})
}
