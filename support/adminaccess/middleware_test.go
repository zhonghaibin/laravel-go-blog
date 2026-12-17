package adminaccess

import "testing"

func TestAdminResourcesRequireModulePermission(t *testing.T) {
	for _, test := range []struct{ method, path, want string }{
		{"GET", "/admin/settings/mail", "settings.manage"}, {"PUT", "/admin/settings/mail", "settings.manage"},
		{"GET", "/admin", "dashboard.view"}, {"GET", "/admin/posts", "posts.view"}, {"GET", "/admin/posts/create", "posts.manage"},
		{"GET", "/admin/posts/23/edit", "posts.manage"}, {"DELETE", "/admin/posts/23", "posts.manage"},
		{"POST", "/admin/categories", "categories.manage"}, {"DELETE", "/admin/navigation/4", "navigation.manage"},
		{"GET", "/admin/users", "users.view"}, {"PUT", "/admin/users/2", "access.manage"}, {"GET", "/admin/groups", "access.manage"},
		{"GET", "/admin/account", "account"}, {"GET", "/admin/unknown", ""}, {"GET", "/admin/navigation-targets", "navigation.view"},
		{"PUT", "/admin/navigation-menus/1", "navigation.manage"}, {"GET", "/admin/visits", "visits.view"},
	} {
		if got := RequestPermission(test.method, test.path); got != test.want {
			t.Errorf("%s %s: %q, want %q", test.method, test.path, got, test.want)
		}
	}
}
