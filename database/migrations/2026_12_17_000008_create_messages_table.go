package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.Comment("会员站内私信；双方独立删除，双方均删除后清除正文")
		table.ID().Comment("站内信主键")
		table.ForeignID("sender_id").Comment("发件用户 ID，关联 users.id；账号删除时级联清除").References("users").CascadeOnDelete()
		table.ForeignID("recipient_id").Comment("收件用户 ID，关联 users.id；账号删除时级联清除").References("users").CascadeOnDelete()
		table.UUID("client_id").Comment("客户端生成的发送请求 UUID；同一发件用户内唯一，用于防止重复发送")
		table.String("subject").Length(100).Comment("私信标题，最多 100 字符，可为空字符串")
		table.Text("body").Comment("私信纯文本正文，最多 5000 字符；双方删除后为空字符串")
		table.Timestamp("read_at").Nullable().Comment("收件人首次标记已读的 UTC 时间；未读时为空")
		table.Timestamp("sender_deleted_at").Nullable().Comment("发件人删除其发件箱记录的 UTC 时间")
		table.Timestamp("recipient_deleted_at").Nullable().Comment("收件人删除其收件箱记录的 UTC 时间")
		table.Timestamp("created_at").Comment("私信创建 UTC 时间")
		table.Timestamp("updated_at").Comment("私信状态最后更新 UTC 时间")
		table.Unique("sender_id", "client_id")
		table.Index("recipient_id", "recipient_deleted_at", "read_at", "id")
		table.Index("sender_id", "sender_deleted_at", "id")
		table.Check("messages_participants_check", "sender_id <> recipient_id")
		table.Check("messages_body_check", "char_length(body) <= 5000 AND (body <> '' OR (sender_deleted_at IS NOT NULL AND recipient_deleted_at IS NOT NULL))")
		table.Check("messages_deleted_content_check", "sender_deleted_at IS NULL OR recipient_deleted_at IS NULL OR (subject = '' AND body = '')")
	})
}
