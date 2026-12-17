package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createUserFollowsTable(ctx context.Context) error {
	return schema.Create(ctx, "user_follows", func(table *schema.Blueprint) {
		table.Comment("用户关注关系；每对用户按关注方向唯一，不允许关注自己")
		table.ID().Comment("关注关系主键")
		table.ForeignID("follower_id").Comment("发起关注的用户 ID，关联 users.id").References("users").CascadeOnDelete()
		table.ForeignID("followed_id").Comment("被关注的用户 ID，关联 users.id").References("users").CascadeOnDelete()
		table.Timestamp("created_at").Comment("关注创建时间，UTC")
		table.Timestamp("updated_at").Comment("关注关系更新时间，UTC")
		table.Unique("follower_id", "followed_id")
		table.Index("followed_id", "follower_id")
		table.Check("user_follows_distinct_users_check", "follower_id <> followed_id")
	})
}
