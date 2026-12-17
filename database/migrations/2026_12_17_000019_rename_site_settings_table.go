package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

func renameSiteSettingsTable(ctx context.Context) error {
	oldExists, err := schema.HasTable(ctx, "blog_settings")
	if err != nil {
		return err
	}
	newExists, err := schema.HasTable(ctx, "site_settings")
	if err != nil {
		return err
	}
	if oldExists && newExists {
		return fmt.Errorf("rename site settings: both source and destination tables exist; resolve the conflict before retrying")
	}
	if !oldExists && !newExists {
		return fmt.Errorf("rename site settings: source table is missing")
	}
	if oldExists {
		if err := schema.Rename(ctx, "blog_settings", "site_settings"); err != nil {
			return err
		}
	}
	return schema.Alter(ctx, "site_settings", func(table *schema.Blueprint) {
		table.Comment("站点全局设置，使用固定 ID 为 1 的配置记录")
	})
}
