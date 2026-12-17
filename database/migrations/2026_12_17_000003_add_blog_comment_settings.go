package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addBlogCommentSettings(ctx context.Context) error {
	return schema.Alter(ctx, "blog_settings", func(table *schema.Blueprint) {
		table.Boolean("comments_enabled").Default(true)
		table.Boolean("comments_require_approval").Default(true)
	})
}
