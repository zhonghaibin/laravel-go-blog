package actions

import (
	"context"
	"strings"

	"app/lang"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type AdminGroupInput struct {
	CurrentPassword string   `json:"-"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Enabled         bool     `json:"enabled"`
	Permissions     []string `json:"permissions"`
	Version         int64    `json:"version"`
}

// The settings row serializes group edits, member assignments and super administrator changes.
func LockAdminAuthority(ctx context.Context, password string) (models.User, error) {
	return LockAdminAuthorityFor(ctx, password, "access.manage")
}

func LockAdminAuthorityFor(ctx context.Context, password, permission string) (models.User, error) {
	settings, err := model.Query[models.SiteSetting]().LockForUpdate().Find(ctx, 1)
	if err != nil {
		return models.User{}, err
	}
	current := models.CurrentUser(ctx)
	if current == nil {
		return models.User{}, auth.ErrUnauthenticated
	}
	actor, err := model.Query[models.User]().SharedLock().Find(ctx, current.ID)
	if err != nil {
		return actor, err
	}
	if !hash.Check(password, actor.Password) {
		return actor, invalidAdminField("current_password", "validation.current_password")
	}
	access, err := models.LoadAdminAccess(ctx, &actor)
	if err != nil {
		return actor, err
	}
	if (settings.RequireEmailVerification && !actor.HasVerifiedEmail()) || !models.HasAdminPermission(models.WithAdminAccess(ctx, access), &actor, permission) {
		return actor, web.Errorf(403, "%s", lang.Text("admin.permissions_changed"))
	}
	return actor, nil
}
func SaveAdminGroup(ctx context.Context, id int64, input AdminGroupInput) error {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return invalidAdminField("name", "access.name_required")
	}
	permissions, valid := models.NormalizeAdminPermissions(input.Permissions)
	if !valid {
		return invalidAdminField("permissions", "access.permissions_invalid")
	}
	if input.Enabled && len(permissions) == 0 {
		return invalidAdminField("permissions", "access.permissions_required")
	}
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		actor, err := LockAdminAuthority(ctx, input.CurrentPassword)
		if err != nil {
			return err
		}
		group := models.AdminGroup{Version: 1}
		if id != 0 {
			group, err = model.Query[models.AdminGroup]().LockForUpdate().Find(ctx, id)
			if err != nil {
				return err
			}
			if group.Version != input.Version {
				return web.Errorf(409, "%s", lang.Text("access.stale"))
			}
			if err := protectOwnAdminGroup(ctx, actor, id); err != nil {
				return err
			}
			group.Version++
		}
		group.Name, group.NameKey, group.Description, group.Enabled = name, strings.ToLower(name), strings.TrimSpace(input.Description), input.Enabled
		if id == 0 {
			err = model.Create(ctx, &group)
		} else {
			err = model.Save(ctx, &group)
		}
		if err != nil {
			return err
		}
		if _, err := db.Table("admin_group_permissions").WhereEq("group_id", group.ID).Delete(ctx); err != nil {
			return err
		}
		for _, code := range permissions {
			if err := db.Table("admin_group_permissions").Insert(ctx, db.Values{"group_id": group.ID, "permission": code}); err != nil {
				return err
			}
		}
		return nil
	})
}
func DeleteAdminGroup(ctx context.Context, id, version int64, password string) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		actor, err := LockAdminAuthority(ctx, password)
		if err != nil {
			return err
		}
		group, err := model.Query[models.AdminGroup]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if group.Version != version {
			return web.Errorf(409, "%s", lang.Text("access.stale"))
		}
		if err := protectOwnAdminGroup(ctx, actor, id); err != nil {
			return err
		}
		used, err := db.Table("admin_group_users").WhereEq("group_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return web.Errorf(409, "%s", lang.Text("access.group_has_users"))
		}
		return model.Delete(ctx, &group)
	})
}
func protectOwnAdminGroup(ctx context.Context, actor models.User, id int64) error {
	if actor.IsAdmin {
		return nil
	}
	own, err := db.Table("admin_group_users").WhereEq("group_id", id).WhereEq("user_id", actor.ID).Exists(ctx)
	if err != nil {
		return err
	}
	if own {
		return web.Errorf(409, "%s", lang.Text("access.own_group"))
	}
	return nil
}
func AssignAdminGroups(ctx context.Context, userID int64, ids []int64) error {
	if len(ids) > 50 {
		return invalidAdminField("group_ids", "access.groups_invalid")
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if id < 1 || seen[id] {
			return invalidAdminField("group_ids", "access.groups_invalid")
		}
		seen[id] = true
	}
	if len(ids) > 0 {
		groups, err := model.Query[models.AdminGroup]().WhereIn("id", ids).OrderBy("id").SharedLock().Get(ctx)
		if err != nil {
			return err
		}
		if len(groups) != len(ids) {
			return invalidAdminField("group_ids", "access.groups_invalid")
		}
	}
	if _, err := db.Table("admin_group_users").WhereEq("user_id", userID).Delete(ctx); err != nil {
		return err
	}
	for _, id := range ids {
		if err := db.Table("admin_group_users").Insert(ctx, db.Values{"group_id": id, "user_id": userID}); err != nil {
			return err
		}
	}
	return nil
}
func invalidAdminField(field, key string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{lang.Text(key)}}}}
}
