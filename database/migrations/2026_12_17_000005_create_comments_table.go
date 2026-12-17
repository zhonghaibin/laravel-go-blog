package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable()
		table.Text("body")
		table.String("status").Length(20).Default("pending")
		table.BigInteger("version").Default(1)
		table.ForeignID("moderated_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("moderated_at").Nullable()
		table.Timestamp("removed_at").Nullable()
		table.Timestamps()
		table.Unique("post_id", "id")
		table.Foreign("post_id", "parent_id").References("comments", "post_id", "id").CascadeOnDelete()
		table.Index("post_id", "status", "id")
		table.Index("user_id", "id")
		table.Index("parent_id", "status", "id")
		table.Index("status", "id")
		table.Check("comments_status_check", "status IN ('pending', 'approved', 'rejected')")
		table.Check("comments_version_check", "version > 0")
		table.Check("comments_parent_check", "parent_id IS NULL OR parent_id <> id")
	})
}
