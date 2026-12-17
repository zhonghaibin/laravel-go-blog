package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addUserMessagePrivacy(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("message_privacy").Length(20).Default("everyone").Comment("私信接收范围：everyone 所有用户，closed 关闭，following 仅本人关注的人，mutual 仅互相关注的人")
		table.BigInteger("privacy_version").Default(1).Comment("私信隐私设置版本号，防止多页面并发覆盖")
		table.Check("users_message_privacy_check", "message_privacy IN ('everyone', 'closed', 'following', 'mutual') AND privacy_version >= 1")
	})
}
