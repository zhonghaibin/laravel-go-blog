package models

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestAdminPermissionsRemainScopedAndDefaultDeny(t *testing.T) {
	user := &User{ID: 31}
	if CanAccessAdmin(t.Context(), user) {
		t.Fatal("unassigned user gained access")
	}
	input := []string{"posts.view"}
	ctx := WithAdminAccess(t.Context(), AdminAccess{UserID: user.ID, Permissions: input})
	input[0] = "access.manage"
	if !HasAdminPermission(ctx, user, "posts.view") || HasAdminPermission(ctx, user, "posts.manage") || HasAdminPermission(ctx, user, "access.manage") {
		t.Fatal("view permission escalated")
	}
	if CanAccessAdmin(ctx, &User{ID: 32}) || CanAccessAdmin(context.Background(), user) {
		t.Fatal("permissions leaked between users or requests")
	}
	snapshot := AccessFor(ctx, user)
	snapshot.Permissions[0] = "access.manage"
	if HasAdminPermission(ctx, user, "access.manage") {
		t.Fatal("caller mutated request access")
	}
	if AdminHome(ctx, user) != "/admin/posts" {
		t.Fatal("incorrect landing page")
	}
	if err := UpdatePost(&Post{UserID: 55})(ctx, user); err == nil {
		t.Fatal("read-only user updated another author's post")
	}
	manage := WithAdminAccess(ctx, AdminAccess{UserID: user.ID, Permissions: []string{"posts.view", "posts.manage", "comments.manage"}})
	if err := UpdatePost(&Post{UserID: 55})(manage, user); err != nil {
		t.Fatal(err)
	}
	if err := DeleteComment(&Comment{UserID: 55})(manage, user); err != nil {
		t.Fatal(err)
	}
	if err := DeleteComment(&Comment{UserID: 55})(ctx, user); err == nil {
		t.Fatal("post reader deleted another user's comment")
	}
}
func TestAdminPermissionCatalogAndDependencies(t *testing.T) {
	codes := map[string]bool{}
	for _, permission := range AdminPermissions() {
		if codes[permission.Code] || permission.Label == "" || strings.HasPrefix(permission.Label, "access.") {
			t.Fatalf("invalid permission: %+v", permission)
		}
		codes[permission.Code] = true
		if !HasAdminPermission(t.Context(), &User{IsAdmin: true}, permission.Code) {
			t.Fatal("super administrator lacks permission")
		}
	}
	if HasAdminPermission(t.Context(), &User{IsAdmin: true}, "unknown.manage") {
		t.Fatal("unknown permission accepted")
	}
	for _, input := range [][]string{{"unknown.manage"}, {"posts.view", "posts.view"}} {
		if _, ok := NormalizeAdminPermissions(input); ok {
			t.Fatalf("accepted invalid permissions: %v", input)
		}
	}
	normalized, ok := NormalizeAdminPermissions([]string{"posts.manage", "access.manage"})
	if !ok || !slices.Contains(normalized, "posts.view") || !slices.Contains(normalized, "users.view") {
		t.Fatalf("missing view dependency: %v", normalized)
	}
}
