package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCommentLikesTable(ctx context.Context) error {
	return schema.Create(ctx, "comment_likes", func(table *schema.Blueprint) {
		table.Comment("评论点赞关系；每名用户对同一条评论最多点赞一次")
		table.ID().Comment("评论点赞主键")
		table.ForeignID("comment_id").Comment("评论 ID，关联 comments.id；评论物理删除时级联清除").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Comment("点赞用户 ID，关联 users.id；用户删除时级联清除").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").Comment("点赞创建 UTC 时间")
		table.Unique("comment_id", "user_id")
		table.Index("user_id", "id")
	})
}
