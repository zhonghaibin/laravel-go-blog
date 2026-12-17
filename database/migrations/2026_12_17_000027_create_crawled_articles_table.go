package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCrawledArticlesTable(ctx context.Context) error {
	return schema.Create(ctx, "crawled_articles", func(t *schema.Blueprint) {
		t.Comment("待审核的采集文章，与正式文章隔离；同来源 URL 去重并记录转入结果")
		t.ID().Comment("采集文章主键")
		t.ForeignID("source_id").Comment("来源 ID，关联 crawler_sources.id，删除来源时级联删除采集内容").References("crawler_sources").CascadeOnDelete()
		t.ForeignID("run_id").Comment("首次采集任务 ID，关联 crawler_runs.id").References("crawler_runs").CascadeOnDelete()
		t.String("source_url").Length(2000).Comment("规范化的文章来源地址")
		t.String("url_hash").Length(64).Comment("来源地址 SHA-256，用于同来源去重")
		t.String("title").Comment("采集或人工修订的文章标题，最多 255 字符")
		t.LongText("body").Comment("经过白名单清洗的 HTML 正文")
		t.String("summary").Length(300).Default("").Comment("采集或人工修订的纯文本摘要")
		t.ForeignID("post_id").Nullable().Comment("转入后的正式文章 ID，关联 posts.id；文章删除后置空且不清除转入记录").References("posts").NullOnDelete()
		t.Timestamp("imported_at").Nullable().Comment("首次转入文章表的时间，防止重复转入，文章删除后仍保留")
		t.BigInteger("version").Default(1).Comment("内容版本号，修改、删除和转入时校验")
		t.Timestamp("created_at").Comment("首次采集时间，UTC")
		t.Timestamp("updated_at").Comment("内容或转入状态最后更新时间，UTC")
		t.Unique("source_id", "url_hash")
		t.Index("source_id", "imported_at", "id")
		t.Index("run_id", "id")
		t.Check("crawled_articles_version_check", "version >= 1")
		t.Check("crawled_articles_content_check", "CHAR_LENGTH(TRIM(title)) >= 1 AND CHAR_LENGTH(TRIM(body)) >= 1")
		t.Check("crawled_articles_import_check", "post_id IS NULL OR imported_at IS NOT NULL")
	})
}
