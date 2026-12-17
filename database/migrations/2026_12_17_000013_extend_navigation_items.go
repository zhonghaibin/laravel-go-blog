package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func extendNavigationItems(ctx context.Context) error {
	return schema.Alter(ctx, "navigation_items", func(table *schema.Blueprint) {
		table.Enum("kind", "link", "category", "page", "static").Comment("导航目标类型：link 自定义链接，category 博客分类，page 独立内容页，static 固定功能链接").Change()
		table.ForeignID("parent_id").Nullable().Comment("父导航项 ID，关联 navigation_items.id；为空时为主菜单，仅支持两级").References("navigation_items").RestrictOnDelete()
		table.ForeignID("page_id").Nullable().Comment("独立内容页 ID，关联 pages.id；仅 page 类型使用").Constrained().RestrictOnDelete()
		table.String("static_key").Length(30).Default("").Comment("固定链接键；仅 static 类型使用，取服务端白名单")
		table.String("children_mode").Length(20).Default("manual").Comment("子菜单来源：manual 手动配置，none 不显示，categories 自动展示可见博客分类")
		table.Index("parent_id", "sort_order", "id")
		table.Check("navigation_items_parent_check", "parent_id IS NULL OR parent_id <> id")
		table.Check("navigation_items_children_mode_check", "children_mode IN ('manual', 'none', 'categories')")
		table.Check("navigation_items_target_check", "(kind = 'link' AND url <> '' AND category_id IS NULL AND page_id IS NULL AND static_key = '') OR (kind = 'category' AND category_id IS NOT NULL AND page_id IS NULL AND url = '' AND static_key = '') OR (kind = 'page' AND page_id IS NOT NULL AND category_id IS NULL AND url = '' AND static_key = '') OR (kind = 'static' AND static_key <> '' AND category_id IS NULL AND page_id IS NULL AND url = '')")
	})
}
