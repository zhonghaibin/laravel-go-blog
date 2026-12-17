package migrations

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addPostPublishingFields(ctx context.Context) error {
	if err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Enum("body_format", "plain", "html").Default("plain")
		table.String("summary").Length(300).Default("")
		table.String("category").Length(50).Default("随笔")
		table.Enum("status", "draft", "published").Default("published")
		table.Timestamp("published_at").Nullable()
		table.Index("status", "published_at", "id")
		table.Index("user_id", "status", "updated_at")
		table.Index("category", "status")
	}); err != nil {
		return err
	}
	_, err := db.Table("posts").WhereNull("published_at").WhereEq("status", "published").Update(ctx, db.Values{"published_at": db.Raw("created_at")})
	return err
}
