package migrations

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addTableAndColumnComments(ctx context.Context) error {
	if dialect := db.From(ctx).Dialect(); dialect != db.Postgres {
		return fmt.Errorf("database comments require PostgreSQL, got %s", dialect)
	}

	cfg := config.From(ctx)
	tables := []struct {
		name    string
		comment string
		columns [][2]string
	}{
		{"users", "用户账号、邮箱验证状态与个人资料", [][2]string{
			{"id", "用户主键"},
			{"name", "用户昵称"},
			{"email", "登录邮箱，全站唯一"},
			{"email_verified_at", "当前邮箱验证通过时间；空表示尚未验证"},
			{"password", "登录密码哈希，不保存明文密码"},
			{"remember_token", "记住登录状态的认证令牌；空表示未设置"},
			{"created_at", "账号创建时间"},
			{"updated_at", "账号最后更新时间"},
			{"is_admin", "是否为博客管理员：true 是，false 否"},
			{"admin_version", "管理员权限变更版本号，用于检测并发修改"},
			{"bio", "个人简介；空字符串表示未填写"},
			{"avatar_url", "头像 HTTP/HTTPS 地址；空字符串表示未设置"},
			{"website", "个人网站 HTTP/HTTPS 地址；空字符串表示未填写"},
			{"profile_version", "个人资料与邮箱变更版本号，用于检测并发修改"},
		}},
		{"posts", "博客文章、发布状态、分类与 SEO 设置", [][2]string{
			{"id", "文章主键"},
			{"user_id", "文章作者 ID，关联 users.id"},
			{"title", "文章标题"},
			{"body", "文章正文，内容格式由 body_format 指定"},
			{"version", "文章版本号，用于检测并发修改"},
			{"created_at", "文章创建时间"},
			{"updated_at", "文章最后更新时间"},
			{"body_format", "正文格式：plain 纯文本，html 富文本"},
			{"summary", "自定义文章摘要；空字符串时从正文生成"},
			{"category", "分类名称兼容字段，分类更名时同步更新"},
			{"status", "发布状态：draft 草稿，published 已发布；公开展示还需检查发布时间"},
			{"published_at", "文章发布时间，可设未来时间定时发布；空表示未设置"},
			{"seo_title", "自定义 SEO 标题；空字符串时使用文章标题"},
			{"seo_description", "自定义 SEO 描述；空字符串时使用摘要或正文摘录"},
			{"seo_noindex", "是否禁止搜索引擎收录：true 禁止，false 仍受站点收录设置控制"},
			{"category_id", "所属分类 ID，关联 categories.id；空时兼容历史分类名称"},
			{"comments_enabled", "文章评论开关：true 开启，仍受全站评论开关限制"},
		}},
		{"categories", "文章分类及其前台可见性与排序", [][2]string{
			{"id", "分类主键"},
			{"name", "分类显示名称"},
			{"name_key", "去除首尾空白并转为小写的分类名称，用于唯一性校验"},
			{"description", "分类描述；空字符串表示未填写"},
			{"sort_order", "显示排序值，数值越小越靠前"},
			{"is_visible", "前台是否可见：true 显示，false 隐藏"},
			{"is_default", "是否为默认分类：true 是，默认分类不允许删除"},
			{"version", "分类版本号，用于检测并发修改"},
			{"created_at", "分类创建时间"},
			{"updated_at", "分类最后更新时间"},
		}},
		{"navigation_items", "站点页头与页脚导航配置", [][2]string{
			{"id", "导航项主键"},
			{"label", "导航显示文字"},
			{"kind", "导航类型：link 自定义链接，category 分类链接"},
			{"url", "自定义链接地址；分类导航使用关联分类生成地址"},
			{"category_id", "分类导航关联的分类 ID，关联 categories.id；自定义链接可为空"},
			{"position", "显示位置：header 页头，footer 页脚"},
			{"sort_order", "同一位置的排序值，数值越小越靠前"},
			{"enabled", "是否启用导航项：true 启用，false 停用"},
			{"open_in_new_tab", "是否在新标签页打开：true 是，false 否"},
			{"version", "导航项版本号，用于检测并发修改"},
			{"created_at", "导航项创建时间"},
			{"updated_at", "导航项最后更新时间"},
		}},
		{"blog_settings", "博客全站设置，使用固定 ID 为 1 的配置记录", [][2]string{
			{"id", "站点设置主键，应用使用固定值 1"},
			{"name", "站点名称"},
			{"description", "站点默认 SEO 描述"},
			{"image", "站点默认社交分享图片地址"},
			{"indexable", "是否允许搜索引擎收录：true 允许，false 全站禁止"},
			{"footer_text", "页脚文字；空字符串时使用应用默认文字"},
			{"registration_open", "是否开放用户注册：true 开放，false 关闭"},
			{"configured", "后台是否已保存站点配置：false 时 SEO 设置使用环境配置"},
			{"version", "站点设置版本号，用于检测并发修改"},
			{"created_at", "站点设置创建时间"},
			{"updated_at", "站点设置最后更新时间"},
			{"comments_enabled", "全站评论开关：true 允许新增和编辑，false 关闭新增和编辑"},
			{"comments_require_approval", "普通用户评论是否需要审核：true 需要，false 自动通过"},
		}},
		{"comments", "文章评论、一级回复与审核记录，删除正文后保留回复关系", [][2]string{
			{"id", "评论主键"},
			{"post_id", "所属文章 ID，关联 posts.id"},
			{"user_id", "评论作者 ID，关联 users.id"},
			{"parent_id", "同一文章的一级父评论 ID；空表示一级评论"},
			{"body", "评论纯文本正文，接口最多 2000 字；删除后清空"},
			{"status", "审核状态：pending 待审核，approved 已通过，rejected 已拒绝"},
			{"version", "评论版本号，用于检测编辑、审核和删除时的并发修改"},
			{"moderated_by", "审核或直接发表该评论的管理员 ID，关联 users.id；重新编辑或管理员账号删除后可为空"},
			{"moderated_at", "管理员审核或直接发表时间；重新编辑后清空，空表示未记录"},
			{"removed_at", "评论正文删除时间；非空表示已删除并保留关系占位"},
			{"created_at", "评论创建时间"},
			{"updated_at", "评论最后更新时间"},
		}},
		{cmp.Or(cfg.Session.Table, "sessions"), "数据库会话存储", [][2]string{
			{"id", "会话唯一标识"},
			{"user_id", "关联的登录用户 ID；游客会话可为空"},
			{"ip_address", "会话客户端 IP 地址；可为空"},
			{"user_agent", "会话客户端 User-Agent；可为空"},
			{"payload", "序列化会话数据"},
			{"last_activity", "会话最后活跃时间，用于判断会话过期"},
		}},
		{cmp.Or(cfg.Cache.Table, "cache"), "数据库缓存存储", [][2]string{
			{"key", "缓存键，唯一标识一项缓存"},
			{"value", "编码后的缓存值"},
			{"expiration", "缓存到期时间，用于清理过期缓存"},
		}},
		{cmp.Or(cfg.Cache.LockTable, "cache_locks"), "数据库缓存分布式锁", [][2]string{
			{"key", "锁键，唯一标识一个锁资源"},
			{"owner", "锁持有者令牌，用于验证释放锁的权限"},
			{"expiration", "锁租约到期时间"},
		}},
		{cmp.Or(cfg.Queue.Connections["database"].Table, "jobs"), "等待执行或已被预留的队列任务", [][2]string{
			{"id", "队列记录主键"},
			{"queue", "任务所属队列名称"},
			{"payload", "序列化任务及执行所需元数据"},
			{"attempts", "任务已尝试执行次数"},
			{"reserved_at", "任务被工作进程预留的时间；空表示未预留"},
			{"available_at", "任务允许开始执行的时间"},
			{"created_at", "任务入队时间"},
		}},
		{cmp.Or(cfg.Queue.Failed.Table, "failed_jobs"), "重试耗尽或永久失败的队列任务记录", [][2]string{
			{"id", "失败记录主键"},
			{"job_id", "原任务唯一标识，用于查询与重试"},
			{"connection", "原任务所属队列连接名称"},
			{"queue", "原任务所属队列名称"},
			{"payload", "原任务序列化内容，用于失败后重试"},
			{"error", "任务失败的错误信息"},
			{"failed_at", "任务被记录为失败的时间"},
		}},
		{cmp.Or(cfg.Queue.Batches.Table, "job_batches"), "队列任务批次及执行进度", [][2]string{
			{"id", "任务批次唯一标识"},
			{"name", "批次显示名称；可为空"},
			{"total_jobs", "批次任务总数，包含动态追加的任务"},
			{"pending_jobs", "尚未成功或跳过的任务数量"},
			{"failed_jobs", "永久失败的任务数量"},
			{"options", "序列化批次选项与回调配置"},
			{"created_at", "批次创建时间"},
			{"cancelled_at", "批次取消时间；空表示未取消"},
			{"finished_at", "批次全部任务结束时间；空表示尚未结束"},
		}},
		{cmp.Or(cfg.Queue.Batches.JobsTable, "job_batch_jobs"), "队列批次成员及各任务的执行状态", [][2]string{
			{"batch_id", "所属批次唯一标识，对应 job_batches.id 或配置的批次表"},
			{"job_id", "批次中任务的唯一标识"},
			{"status", "成员状态：pending 待处理，succeeded 成功，failed 失败，skipped 已跳过"},
		}},
		{"migrations", "数据库迁移执行记录，由框架维护", [][2]string{
			{"id", "迁移执行记录主键"},
			{"migration", "已执行迁移的名称"},
			{"batch", "迁移执行批次编号"},
		}},
	}

	for _, table := range tables {
		if err := schema.Alter(ctx, table.name, func(blueprint *schema.Blueprint) {
			blueprint.Comment(table.comment)
		}); err != nil {
			return fmt.Errorf("comment table %s: %w", table.name, err)
		}

		for _, column := range table.columns {
			// PostgreSQL COMMENT requires a string literal rather than a bound parameter.
			statement := "COMMENT ON COLUMN " + db.Postgres.Quote(table.name) + "." + db.Postgres.Quote(column[0]) +
				" IS '" + strings.ReplaceAll(column[1], "'", "''") + "'"
			if _, err := db.Exec(ctx, statement); err != nil {
				return fmt.Errorf("comment column %s.%s: %w", table.name, column[0], err)
			}
		}
	}
	return nil
}
