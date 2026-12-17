package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createAdminGroupUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_group_users", func(table *schema.Blueprint) {
		table.Comment("后台用户组成员关联，用户可属于多个用户组")
		table.ID().Comment("成员关联主键")
		table.ForeignID("group_id").Comment("所属用户组，存在成员时禁止删除组").References("admin_groups").RestrictOnDelete()
		table.ForeignID("user_id").Comment("成员用户主键").Constrained().CascadeOnDelete()
		table.Unique("group_id", "user_id")
		table.Index("user_id")
	})
}
