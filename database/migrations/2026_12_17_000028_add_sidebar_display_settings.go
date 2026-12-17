package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSidebarDisplaySettings(ctx context.Context) error {
	return schema.Alter(ctx, "site_settings", func(table *schema.Blueprint) {
		table.Boolean("show_active_users").Default(true).Comment("是否显示首页和文章详情页的活跃用户模块")
		table.Boolean("show_popular_posts").Default(true).Comment("是否显示首页和文章详情页的热门文章模块")
		table.Boolean("show_latest_comments").Default(true).Comment("是否显示首页和文章详情页的最新评论模块")
	})
}
