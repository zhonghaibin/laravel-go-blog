package migrations

import (
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBlogSettingsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "blog_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(100).Default("")
		table.String("description").Length(300).Default("")
		table.String("image").Length(2000).Default("")
		table.Boolean("indexable").Default(true)
		table.String("footer_text").Length(300).Default("")
		table.Boolean("registration_open").Default(true)
		table.Boolean("configured").Default(false)
		table.BigInteger("version").Default(1)
		table.Timestamps()
	}); err != nil {
		return err
	}
	now := date.Now(ctx)
	return db.Table("blog_settings").Insert(ctx, db.Values{
		"id": 1, "indexable": true, "registration_open": true, "version": 1,
		"created_at": now, "updated_at": now,
	})
}
