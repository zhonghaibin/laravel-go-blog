package migrations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createNavigationMenusTable(ctx context.Context) error {
	if err := schema.Create(ctx, "navigation_menus", func(table *schema.Blueprint) {
		table.Comment("博客导航菜单组，保存页头与页脚的整体启停和编辑版本")
		table.ID().Comment("菜单组主键")
		table.Enum("position", "header", "footer").Unique().Comment("唯一展示位置：header 页头，footer 页脚")
		table.Boolean("enabled").Default(true).Comment("是否整体启用该位置的导航菜单")
		table.BigInteger("version").Default(1).Comment("菜单组版本；任意导航项变更均递增，整组保存必须核对")
		table.Timestamp("created_at").Comment("创建时间，使用 UTC 存储")
		table.Timestamp("updated_at").Comment("最后更新时间，使用 UTC 存储")
		table.Check("navigation_menus_version_check", "version >= 1")
	}); err != nil {
		return err
	}
	now := date.Now(ctx)
	return db.Table("navigation_menus").Insert(ctx, []db.Values{
		{"position": "header", "enabled": true, "version": 1, "created_at": now, "updated_at": now},
		{"position": "footer", "enabled": true, "version": 1, "created_at": now, "updated_at": now},
	}...)
}
