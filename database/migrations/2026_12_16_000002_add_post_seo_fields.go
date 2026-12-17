package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addPostSEOFields(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.String("seo_title").Length(70).Default("")
		table.String("seo_description").Length(200).Default("")
		table.Boolean("seo_noindex").Default(false)
		table.Index("status", "seo_noindex", "id")
	})
}
