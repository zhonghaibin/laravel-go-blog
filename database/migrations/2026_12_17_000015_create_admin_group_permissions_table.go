package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createAdminGroupPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_group_permissions", func(table *schema.Blueprint) {
		table.Comment("后台用户组权限，权限码来自代码中的固定目录")
		table.ID().Comment("用户组权限主键")
		table.ForeignID("group_id").Comment("所属用户组").References("admin_groups").CascadeOnDelete()
		table.String("permission").Length(80).Comment("后台权限码")
		table.Unique("group_id", "permission")
	})
}
