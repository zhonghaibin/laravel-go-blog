package migrations

import (
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMailSettingsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "mail_settings", func(table *schema.Blueprint) {
		table.Comment("站点 SMTP 邮件服务器配置，固定单例，密码加密保存")
		table.ID().Comment("邮件配置主键，固定为一")
		table.Boolean("enabled").Default(false).Comment("是否启用邮件发送")
		table.String("host").Length(253).Default("").Comment("SMTP 服务器主机名或 IP")
		table.Integer("port").Default(587).Comment("SMTP 服务器端口")
		table.String("encryption").Length(16).Default("starttls").Comment("连接加密方式：starttls、tls 或 none")
		table.String("username").Length(255).Default("").Comment("SMTP 认证账号，空表示无需认证")
		table.Text("password").Comment("使用 APP_KEY 加密的 SMTP 密码或授权码，空表示未设置")
		table.String("from_address").Length(255).Default("").Comment("发件人邮箱")
		table.String("from_name").Length(100).Default("").Comment("发件人显示名称")
		table.BigInteger("version").Default(1).Comment("编辑版本，防止并发覆盖")
		table.Timestamp("created_at").Comment("创建时间，UTC")
		table.Timestamp("updated_at").Comment("最后更新时间，UTC")
		table.Check("mail_settings_port_check", "port >= 1 AND port <= 65535")
		table.Check("mail_settings_version_check", "version >= 1")
	}); err != nil {
		return err
	}
	now := date.Now(ctx)
	return db.Table("mail_settings").Insert(ctx, db.Values{
		"id": 1, "enabled": false, "host": "", "port": 587, "encryption": "starttls",
		"username": "", "password": "", "from_address": "", "from_name": "", "version": 1,
		"created_at": now, "updated_at": now,
	})
}
