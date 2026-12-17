package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createPostLikesTable(ctx context.Context) error {
	return schema.Create(ctx, "post_likes", func(table *schema.Blueprint) {
		table.Comment("文章点赞关系；每名用户对同一篇文章最多点赞一次")
		table.ID().Comment("文章点赞主键")
		table.ForeignID("post_id").Comment("文章 ID，关联 posts.id；文章删除时级联清除").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Comment("点赞用户 ID，关联 users.id；用户删除时级联清除").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").Comment("点赞创建 UTC 时间")
		table.Unique("post_id", "user_id")
		table.Index("user_id", "id")
	})
}
