package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCrawlerSourcesTable(ctx context.Context) error {
	return schema.Create(ctx, "crawler_sources", func(t *schema.Blueprint) {
		t.Comment("文章采集来源及 CSS 选择器规则，限公开网站静态 HTML")
		t.ID().Comment("采集来源主键")
		t.String("name").Length(120).Comment("采集来源名称")
		t.JSON("rules").Comment("采集规则 JSON：入口地址、模式、CSS 选择器、页数和文章数上限、请求间隔")
		t.Boolean("enabled").Default(true).Comment("是否允许启动或继续此来源的采集任务")
		t.BigInteger("version").Default(1).Comment("配置版本号，防止并发覆盖")
		t.Timestamp("created_at").Comment("创建时间，UTC")
		t.Timestamp("updated_at").Comment("最后更新时间，UTC")
		t.Index("enabled", "id")
		t.Check("crawler_sources_version_check", "version >= 1")
		t.Check("crawler_sources_name_check", "CHAR_LENGTH(TRIM(name)) >= 1")
	})
}
