package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createUserBlocksTable(ctx context.Context) error {
	return schema.Create(ctx, "user_blocks", func(table *schema.Blueprint) {
		table.Comment("用户拉黑关系；禁止双方私信及新增关注，解除后不恢复原关注")
		table.ID().Comment("拉黑关系主键")
		table.ForeignID("blocker_id").Comment("发起拉黑的用户 ID，关联 users.id").References("users").CascadeOnDelete()
		table.ForeignID("blocked_id").Comment("被拉黑的用户 ID，关联 users.id").References("users").CascadeOnDelete()
		table.Timestamp("created_at").Comment("拉黑创建时间，UTC")
		table.Timestamp("updated_at").Comment("拉黑关系更新时间，UTC")
		table.Unique("blocker_id", "blocked_id")
		table.Index("blocked_id", "blocker_id")
		table.Check("user_blocks_distinct_users_check", "blocker_id <> blocked_id")
	})
}
