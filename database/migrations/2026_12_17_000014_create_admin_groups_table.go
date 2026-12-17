package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createAdminGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_groups", func(table *schema.Blueprint) {
		table.Comment("后台用户组，保存组状态与编辑版本")
		table.ID().Comment("用户组主键")
		table.String("name").Length(80).Comment("用户组名称")
		table.String("name_key").Length(80).Unique().Comment("去除首尾空白并转为小写后的唯一名称")
		table.String("description").Length(300).Default("").Comment("用户组职责说明")
		table.Boolean("enabled").Default(true).Comment("是否启用，停用后所有成员失去本组权限")
		table.BigInteger("version").Default(1).Comment("编辑版本，防止并发覆盖")
		table.Timestamp("created_at").Comment("创建时间，UTC")
		table.Timestamp("updated_at").Comment("最后更新时间，UTC")
		table.Check("admin_groups_version_check", "version >= 1")
	})
}
