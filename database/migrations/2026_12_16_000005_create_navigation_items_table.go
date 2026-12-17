package migrations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createNavigationItemsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "navigation_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("label").Length(50)
		table.Enum("kind", "link", "category")
		table.String("url").Length(2000).Default("")
		table.ForeignID("category_id").Nullable().Constrained().RestrictOnDelete()
		table.Enum("position", "header", "footer")
		table.Integer("sort_order").Default(0)
		table.Boolean("enabled").Default(false)
		table.Boolean("open_in_new_tab").Default(false)
		table.BigInteger("version").Default(1)
		table.Timestamps()
		table.Index("position", "enabled", "sort_order", "id")
	}); err != nil {
		return err
	}
	// Keep seed columns tied to this schema, before later navigation migrations run.
	now := date.Now(ctx)
	return db.Table("navigation_items").Insert(ctx,
		db.Values{"label": "所有文章", "kind": "link", "url": "/", "position": "header", "enabled": true, "version": 1, "created_at": now, "updated_at": now},
		db.Values{"label": "RSS 订阅", "kind": "link", "url": "/feed.xml", "position": "footer", "enabled": true, "version": 1, "created_at": now, "updated_at": now},
	)
}
