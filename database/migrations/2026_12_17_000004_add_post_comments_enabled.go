package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addPostCommentsEnabled(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Boolean("comments_enabled").Default(true)
	})
}
