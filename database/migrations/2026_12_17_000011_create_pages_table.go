package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPagesTable(ctx context.Context) error {
	return schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.Comment("博客独立内容页面，支持草稿、发布与搜索引擎收录设置")
		table.ID().Comment("页面主键")
		table.ForeignID("user_id").Nullable().Comment("创建页面的管理员 ID，关联 users.id；账号删除后置空，保留页面").Constrained().NullOnDelete()
		table.String("title").Comment("页面标题，最多 255 字符")
		table.String("slug").Length(100).Unique().Comment("唯一访问标识，仅小写字母、数字和连接符；首次发布后固定")
		table.LongText("body").Comment("页面正文；HTML 内容在保存前经过白名单过滤")
		table.String("body_format").Length(10).Default("html").Comment("正文格式：html 富文本或 plain 纯文本")
		table.String("summary").Length(300).Default("").Comment("自定义摘要；为空时由正文生成")
		table.String("status").Length(20).Default("draft").Comment("发布状态：draft 草稿或已撤下，published 已发布")
		table.String("seo_title").Length(70).Default("").Comment("SEO 标题；为空时使用页面标题")
		table.String("seo_description").Length(200).Default("").Comment("SEO 描述；为空时使用摘要")
		table.Boolean("seo_noindex").Default(false).Comment("是否禁止搜索引擎收录；为真时不进入站点地图")
		table.Timestamp("published_at").Nullable().Comment("首次发布时间；撤下页面时保留，用于固定访问地址")
		table.BigInteger("version").Default(1).Comment("并发编辑版本号；更新和删除必须携带当前版本")
		table.Timestamp("created_at").Comment("创建时间，使用 UTC 存储")
		table.Timestamp("updated_at").Comment("最后更新时间，使用 UTC 存储")
		table.Index("status", "updated_at", "id")
		table.Index("status", "seo_noindex", "id")
		table.Check("pages_status_check", "status IN ('draft', 'published')")
		table.Check("pages_body_format_check", "body_format IN ('plain', 'html')")
		table.Check("pages_version_check", "version >= 1")
		table.Check("pages_slug_check", "CHAR_LENGTH(slug) >= 1 AND slug = LOWER(slug)")
		table.Check("pages_title_check", "CHAR_LENGTH(TRIM(title)) >= 1")
		table.Check("pages_body_check", "CHAR_LENGTH(TRIM(body)) >= 1")
		table.Check("pages_published_at_check", "status <> 'published' OR published_at IS NOT NULL")
	})
}
