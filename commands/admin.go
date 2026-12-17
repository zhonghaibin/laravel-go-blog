package commands

import (
	"context"
	"errors"
	"flag"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
)

type AdminAccess struct{ revoke bool }

func (*AdminAccess) Name() string { return "admin:access" }
func (*AdminAccess) Description() string {
	return "Grant or revoke site administration for an existing user ID"
}
func (cmd *AdminAccess) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.revoke, "revoke", false, "Revoke administrator access")
}
func (*AdminAccess) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "Existing user ID", Required: true}}
}

func (cmd *AdminAccess) Run(ctx context.Context, c *console.Console) error {
	id, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil || id <= 0 {
		return errors.New(lang.Text("admin.user_id_invalid"))
	}
	err = db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := model.Query[models.SiteSetting]().LockForUpdate().Find(ctx, 1); err != nil {
			return err
		}
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		return model.Update(ctx, &user, db.Values{"is_admin": !cmd.revoke, "admin_version": user.AdminVersion + 1})
	})
	if err != nil {
		return err
	}
	c.Successf(lang.Text("admin.user_permissions_updated"), id)
	return nil
}
