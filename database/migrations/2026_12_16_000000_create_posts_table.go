package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.LongText("body")
		table.BigInteger("version").Default(1)
		table.Timestamps()

		table.Index("user_id")
		table.Index("created_at", "id")
	})
}
