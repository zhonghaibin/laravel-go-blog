package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCrawlerRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "crawler_runs", func(t *schema.Blueprint) {
		t.Comment("文章采集任务与进度，按步骤执行并使用租约防止并发重复处理")
		t.ID().Comment("采集任务主键")
		t.ForeignID("source_id").Comment("来源 ID，关联 crawler_sources.id，删除来源时级联删除").References("crawler_sources").CascadeOnDelete()
		t.ForeignID("requested_by").Nullable().Comment("启动管理员 ID，关联 users.id，账号删除后置空并停止任务").References("users").NullOnDelete()
		t.JSON("rules").Comment("启动时的采集规则快照，配置修改不影响当前任务")
		t.JSON("state").Comment("执行游标 JSON：待发现列表页、已访问列表页、文章 URL 队列和当前文章下标")
		t.String("status").Length(20).Default("queued").Comment("任务状态：queued 等待，running 执行中，completed 完成，partial 部分失败，failed 失败，canceled 已取消")
		t.Integer("pages_count").Default(0).Comment("已处理列表页数量，包含失败请求")
		t.Integer("processed_count").Default(0).Comment("已处理文章 URL 数量")
		t.Integer("saved_count").Default(0).Comment("本任务新增入库文章数量")
		t.Integer("skipped_count").Default(0).Comment("因同来源地址已存在而跳过的文章数量")
		t.Integer("failed_count").Default(0).Comment("采集失败的列表页或文章数量")
		t.Integer("discovered_count").Default(0).Comment("当前发现的去重文章地址数量")
		t.String("error_message").Length(1000).Default("").Comment("最近一条错误提示，供后台展示")
		t.JSON("logs").Comment("最多保留最近 100 条失败记录，包含公开来源 URL 和错误提示")
		t.String("dispatch_token").Length(40).Comment("任务派发代次标识，恢复时更换，阻止旧队列任务或失败回调覆盖新任务")
		t.String("lease_token").Length(40).Default("").Comment("当前步骤的随机执行租约，防止过期执行者覆盖新状态")
		t.Timestamp("lease_expires_at").Nullable().Comment("步骤租约到期时间，过期后可恢复执行")
		t.Timestamp("available_at").Comment("下次允许请求的时间，用于约束请求间隔")
		t.Timestamp("started_at").Nullable().Comment("首次开始执行时间，UTC")
		t.Timestamp("finished_at").Nullable().Comment("任务结束时间，UTC")
		t.BigInteger("version").Default(1).Comment("任务状态版本号，取消和恢复时校验")
		t.Timestamp("created_at").Comment("任务创建时间，UTC")
		t.Timestamp("updated_at").Comment("任务最后推进时间，UTC")
		t.Index("source_id", "status", "id")
		t.Check("crawler_runs_status_check", "status IN ('queued','running','completed','partial','failed','canceled')")
		t.Check("crawler_runs_counts_check", "pages_count >= 0 AND processed_count >= 0 AND saved_count >= 0 AND skipped_count >= 0 AND failed_count >= 0 AND discovered_count >= 0 AND version >= 1")
	})
}
