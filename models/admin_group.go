package models

import (
	"context"
	"sort"
	"time"

	"app/lang"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type AdminGroup struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	NameKey     string    `json:"-"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type AdminAccess struct {
	UserID      int64
	Permissions []string
}
type AdminPermission struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Module string `json:"module"`
}
type adminAccessKey struct{}

func AdminPermissions() []AdminPermission {
	var result []AdminPermission
	for _, module := range []string{"dashboard", "posts", "comments", "categories", "navigation", "settings", "users", "visits", "pages", "albums", "crawlers", "access"} {
		operations := []string{"view", "manage"}
		if module == "dashboard" || module == "visits" || module == "users" {
			operations = []string{"view"}
		}
		if module == "access" {
			operations = []string{"manage"}
		}
		for _, operation := range operations {
			code := module + "." + operation
			result = append(result, AdminPermission{code, lang.Text("access.permission." + code), lang.Text("access.module." + module)})
		}
	}
	return result
}

func NormalizeAdminPermissions(codes []string) ([]string, bool) {
	known := map[string]bool{}
	for _, permission := range AdminPermissions() {
		known[permission.Code] = true
	}
	selected := map[string]bool{}
	for _, code := range codes {
		if !known[code] || selected[code] {
			return nil, false
		}
		selected[code] = true
	}
	if selected["access.manage"] {
		selected["users.view"] = true
	}
	for code := range selected {
		for _, module := range []string{"posts", "comments", "categories", "navigation", "settings", "pages", "albums", "crawlers"} {
			if code == module+".manage" {
				selected[module+".view"] = true
			}
		}
	}
	result := make([]string, 0, len(selected))
	for code := range selected {
		result = append(result, code)
	}
	sort.Strings(result)
	return result, true
}

func WithAdminAccess(ctx context.Context, access AdminAccess) context.Context {
	access.Permissions = append([]string{}, access.Permissions...)
	return context.WithValue(ctx, adminAccessKey{}, access)
}
func AccessFor(ctx context.Context, user *User) AdminAccess {
	if user == nil {
		return AdminAccess{Permissions: []string{}}
	}
	if user.IsAdmin {
		access := AdminAccess{UserID: user.ID, Permissions: []string{}}
		for _, permission := range AdminPermissions() {
			access.Permissions = append(access.Permissions, permission.Code)
		}
		return access
	}
	access, _ := ctx.Value(adminAccessKey{}).(AdminAccess)
	if access.UserID != user.ID {
		return AdminAccess{UserID: user.ID, Permissions: []string{}}
	}
	access.Permissions = append([]string{}, access.Permissions...)
	return access
}
func HasAdminPermission(ctx context.Context, user *User, permission string) bool {
	for _, code := range AccessFor(ctx, user).Permissions {
		if code == permission {
			return true
		}
	}
	return false
}
func AdminPermissionRequired(permission string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return auth.Allow(HasAdminPermission(ctx, user, permission))
	}
}
func CanAccessAdmin(ctx context.Context, user *User) bool {
	return len(AccessFor(ctx, user).Permissions) > 0
}
func AdminHome(ctx context.Context, user *User) string {
	for _, entry := range [][2]string{{"dashboard.view", "/admin"}, {"posts.view", "/admin/posts"}, {"albums.view", "/admin/albums"}, {"crawlers.view", "/admin/crawlers"}, {"comments.view", "/admin/comments"}, {"categories.view", "/admin/categories"}, {"navigation.view", "/admin/navigation"}, {"settings.view", "/admin/settings"}, {"users.view", "/admin/users"}, {"access.manage", "/admin/groups"}} {
		if HasAdminPermission(ctx, user, entry[0]) {
			return entry[1]
		}
	}
	return "/admin/account"
}
func LoadAdminAccess(ctx context.Context, user *User) (AdminAccess, error) {
	access := AdminAccess{Permissions: []string{}}
	if user == nil {
		return access, nil
	}
	access.UserID = user.ID
	if user.IsAdmin {
		return AccessFor(ctx, user), nil
	}
	rows, err := db.Table("admin_group_permissions").
		Join("admin_groups", "admin_groups.id", "=", "admin_group_permissions.group_id").
		Join("admin_group_users", "admin_group_users.group_id", "=", "admin_groups.id").
		WhereEq("admin_group_users.user_id", user.ID).WhereEq("admin_groups.enabled", true).
		Select("admin_group_permissions.permission").Distinct().Get[struct{ Permission string }](ctx)
	if err != nil {
		return access, err
	}
	known := map[string]bool{}
	for _, permission := range AdminPermissions() {
		known[permission.Code] = true
	}
	for _, row := range rows {
		if known[row.Permission] {
			access.Permissions = append(access.Permissions, row.Permission)
		}
	}
	sort.Strings(access.Permissions)
	return access, nil
}
