package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVisitLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "visit_logs", func(table *schema.Blueprint) {
		table.Comment("博客前台页面访问记录；不保存查询参数、认证令牌或请求正文")
		table.ID().Comment("访问记录主键")
		table.ForeignID("user_id").Nullable().Comment("访问时的登录用户 ID，关联 users.id；游客或用户已注销时为空").Constrained().NullOnDelete()
		table.String("path").Length(2048).Comment("访问页面路径，不含查询参数与片段")
		table.String("ip_address").Length(45).Comment("经框架可信代理规则解析的客户端 IP；无法解析时为空字符串")
		table.String("referrer").Length(2048).Comment("来源站点，仅保存 HTTP/HTTPS 协议与主机，不含路径、账号或查询参数")
		table.String("user_agent").Length(512).Comment("客户端 User-Agent，移除控制字符并限制为 512 字符")
		table.Integer("status_code").Comment("处理页面请求时的 HTTP 响应状态码")
		table.BigInteger("duration_ms").Comment("页面处理耗时，单位毫秒；不含访问记录写入与响应传输")
		table.Timestamp("visited_at").Comment("页面请求开始时间，使用 UTC 存储")
		table.Index("visited_at", "id")
		table.Index("ip_address", "visited_at")
		table.Index("user_id", "visited_at")
		table.Check("visit_logs_status_check", "status_code >= 100 AND status_code <= 599")
		table.Check("visit_logs_duration_check", "duration_ms >= 0")
	})
}
