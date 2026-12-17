package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addEmailVerificationSetting(ctx context.Context) error {
	return schema.Alter(ctx, "blog_settings", func(table *schema.Blueprint) {
		table.Boolean("require_email_verification").Default(false).Comment("登录前是否必须验证邮箱，关闭时保留真实验证状态")
	})
}
