package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlbumsTable(ctx context.Context) error {
	return schema.Create(ctx, "albums", func(table *schema.Blueprint) {
		table.Comment("站点相册，由后台维护并按发布状态公开展示")
		table.ID().Comment("相册主键")
		table.String("title").Length(120).Comment("相册名称，最多 120 字符")
		table.String("description").Length(1000).Default("").Comment("相册简介，以纯文本展示")
		table.String("status").Length(20).Default("draft").Comment("相册发布状态：draft 隐藏，published 公开")
		table.Integer("sort_order").Default(0).Comment("相册排序值，数值越小越靠前，同值按主键倒序")
		table.BigInteger("version").Default(1).Comment("相册版本号，编辑和删除时校验以防并发覆盖")
		table.Timestamp("created_at").Comment("相册创建时间，UTC")
		table.Timestamp("updated_at").Comment("相册最后更新时间，UTC")
		table.Index("status", "sort_order", "id")
		table.Check("albums_status_check", "status IN ('draft', 'published')")
		table.Check("albums_version_sort_check", "version >= 1 AND sort_order >= 0 AND sort_order <= 10000")
	})
}
