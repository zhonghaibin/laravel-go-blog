package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestAdminGroupAuthorizationAndRevocationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	user := models.User{ID: 76, Name: "只读编辑", EmailVerifiedAt: new(time.Now())}
	codes := []string{"posts.view"}
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, current *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: current.ID, Permissions: codes}, nil
	}
	reader := client.ActingAs(&user)
	reader.Get("/admin/login").AssertRedirect("/admin/posts")
	reader.Get("/admin").AssertForbidden()
	reader.Get("/admin/posts/create").AssertForbidden()
	reader.PutJSON("/admin/posts/2", map[string]any{}).AssertForbidden()
	reader.GetJSON("/admin/groups").AssertForbidden()
	reader.PostJSON("/admin/groups", map[string]any{}).AssertForbidden()
	reader.PutJSON("/admin/users/4", map[string]any{}).AssertForbidden()
	reader.PostJSON("/admin/categories", map[string]any{}).AssertForbidden()
	reader.PostJSON("/admin/navigation", map[string]any{}).AssertForbidden()
	reader.GetJSON("/categories?all=true").AssertForbidden()
	reader.GetJSON("/navigation?all=true").AssertForbidden()
	reader.Get("/admin/account").AssertOK().AssertProp("auth.user.can_access_admin", true)
	codes = nil
	reader.Get("/admin/account").AssertForbidden()
	codes = []string{"categories.view"}
	reader.PostJSON("/admin/categories", map[string]any{}).AssertForbidden()
	reader.PutJSON("/admin/categories/2", map[string]any{}).AssertForbidden()
	reader.DeleteJSON("/admin/categories/2", map[string]any{}).AssertForbidden()
	client.Get("/admin/groups").AssertRedirect("/admin/login")
	client.GetJSON("/admin/groups").AssertUnauthorized()
}
func TestAdminGroupsLifecycleAndAssignment(t *testing.T) {
	client := tests.New(t)
	super := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	user := client.Create(factories.User)
	admin := client.ActingAs(&super)
	input := map[string]any{"name": "文章编辑", "description": "管理文章", "enabled": true, "permissions": []string{"posts.manage"}, "current_password": "wrong"}
	admin.PostJSON("/admin/groups", input).AssertUnprocessable().AssertInvalid("current_password")
	input["current_password"] = "password"
	input["permissions"] = []string{"not.a.permission"}
	admin.PostJSON("/admin/groups", input).AssertUnprocessable().AssertInvalid("permissions")
	input["permissions"] = []string{"posts.manage"}
	admin.PostJSON("/admin/groups", input).AssertRedirect("/admin/groups")
	group, err := model.Query[models.AdminGroup]().WhereEq("name_key", "文章编辑").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_group_permissions", db.Values{"group_id": group.ID, "permission": "posts.view"})
	admin.PostJSON("/admin/groups", input).AssertUnprocessable().AssertInvalid("name")
	admin.Get("/admin/groups").AssertOK().AssertInertia("Admin/Groups").AssertProp("groups.data.0.members_count", 0)
	assignment := map[string]any{"group_ids": []int64{group.ID}, "version": user.AdminVersion, "current_password": "password"}
	userPath := fmt.Sprintf("/admin/users/%d", user.ID)
	groupPath := fmt.Sprintf("/admin/groups/%d", group.ID)
	admin.PutJSON(userPath, assignment).AssertRedirect("/admin/users")
	client.AssertDatabaseHas("admin_group_users", db.Values{"user_id": user.ID, "group_id": group.ID})
	admin.PutJSON(userPath, assignment).AssertConflict()
	admin.DeleteJSON(groupPath, map[string]any{"version": group.Version, "current_password": "password"}).AssertConflict()
	member := client.ActingAs(&user)
	member.Get("/admin/login").AssertRedirect("/admin/posts")
	member.Get("/admin/posts/create").AssertOK()
	member.Get("/admin/users").AssertForbidden()
	member.Get("/admin/groups").AssertForbidden()
	client.Post("/admin/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/admin/posts")
	input["version"], input["enabled"] = group.Version, false
	admin.PutJSON(groupPath, input).AssertRedirect("/admin/groups")
	member.Get("/admin/account").AssertForbidden()
	member.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	admin.PutJSON(groupPath, input).AssertConflict()
	assignment["version"], assignment["group_ids"] = user.AdminVersion+1, []int64{}
	admin.PutJSON(userPath, assignment).AssertRedirect("/admin/users")
	admin.DeleteJSON(groupPath, map[string]any{"version": group.Version + 1, "current_password": "password"}).AssertRedirect("/admin/groups")
	client.AssertModelMissing(&group)
	client.AssertDatabaseMissing("admin_group_permissions", db.Values{"group_id": group.ID})
}
func TestAdminGroupsUnionAndProtectedChanges(t *testing.T) {
	client := tests.New(t)
	super := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	user := client.Create(factories.User)
	target := client.Create(factories.User)
	first := client.Create(factories.AdminGroup)
	second := client.Create(factories.AdminGroup)
	for _, row := range []db.Values{
		{"group_id": first.ID, "permission": "access.manage"}, {"group_id": first.ID, "permission": "users.view"},
		{"group_id": second.ID, "permission": "posts.view"},
	} {
		if err := db.Table("admin_group_permissions").Insert(client.Context(), row); err != nil {
			t.Fatal(err)
		}
	}
	admin := client.ActingAs(&super)
	admin.PutJSON(fmt.Sprintf("/admin/users/%d", user.ID), map[string]any{"group_ids": []int64{first.ID, second.ID}, "version": user.AdminVersion, "current_password": "password"}).AssertRedirect("/admin/users")
	access, err := models.LoadAdminAccess(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	ctx := models.WithAdminAccess(client.Context(), access)
	if !models.HasAdminPermission(ctx, &user, "posts.view") || !models.HasAdminPermission(ctx, &user, "access.manage") {
		t.Fatal("group permissions were not merged")
	}
	manager := client.ActingAs(&user)
	manager.Get("/admin/groups").AssertOK()
	manager.Get("/admin/users").AssertOK()
	manager.PutJSON(fmt.Sprintf("/admin/groups/%d", first.ID), map[string]any{"name": "不能修改本人组", "enabled": true, "permissions": []string{"access.manage"}, "version": first.Version, "current_password": "password"}).AssertConflict()
	manager.PutJSON(fmt.Sprintf("/admin/users/%d", super.ID), map[string]any{"is_admin": false, "version": super.AdminVersion, "current_password": "password"}).AssertForbidden()
	manager.PutJSON(fmt.Sprintf("/admin/users/%d", target.ID), map[string]any{"is_admin": true, "version": target.AdminVersion, "current_password": "password"}).AssertForbidden()
	manager.PutJSON(fmt.Sprintf("/admin/users/%d", target.ID), map[string]any{"group_ids": []int64{first.ID, first.ID}, "version": target.AdminVersion, "current_password": "password"}).AssertUnprocessable().AssertInvalid("group_ids")
	client.AssertDatabaseMissing("admin_group_users", db.Values{"user_id": target.ID})
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "is_admin": false, "admin_version": target.AdminVersion})
}

func TestAdminAccessLookupFailureDeniesRequestsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	services.From(client.Context()).LoadAdminAccess = func(context.Context, *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{}, errors.New("access unavailable")
	}
	client.ActingAs(&models.User{ID: 78, EmailVerifiedAt: new(time.Now())}).GetJSON("/admin/account").AssertInternalServerError()
}
