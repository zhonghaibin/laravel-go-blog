package feature_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSidebarSettingsReadAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	base := services.From(client.Context())
	if !base.Site.ShowActiveUsers || !base.Site.ShowPopularPosts || !base.Site.ShowLatestComments {
		t.Fatal("sidebar modules must be enabled by default")
	}
	settings := models.SiteSetting{
		ID: 1, Version: 1, Indexable: true, RegistrationOpen: true,
		ShowActiveUsers: false, ShowPopularPosts: true, ShowLatestComments: false,
	}
	base.LoadSiteSettings = func(context.Context) (models.SiteSetting, error) { return settings, nil }
	user := models.User{ID: 42, IsAdmin: true}
	admin := client.ActingAs(&user)
	admin.GetJSON("/admin/settings").AssertOK().
		AssertJSONPath("settings.show_active_users", false).
		AssertJSONPath("settings.show_popular_posts", true).
		AssertJSONPath("settings.show_latest_comments", false)
	admin.Get("/admin/settings").AssertOK().AssertInertia("Admin/Settings").
		AssertProp("settings.show_active_users", false).
		AssertProp("settings.show_popular_posts", true).
		AssertProp("settings.show_latest_comments", false)
	for _, field := range []string{"show_active_users", "show_popular_posts", "show_latest_comments"} {
		form := map[string]any{
			"name": "站点", "description": "说明", "indexable": true,
			"registration_open": true, "version": 1, field: "invalid",
		}
		admin.PutJSON("/admin/settings", form).AssertUnprocessable().AssertInvalid(field)
		client.PutJSON("/admin/settings", form).AssertUnauthorized()
		client.ActingAs(&models.User{ID: 23}).PutJSON("/admin/settings", form).AssertForbidden()
	}
	base.LoadAdminAccess = func(context.Context, *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: 23, Permissions: []string{"settings.view"}}, nil
	}
	reader := client.ActingAs(&models.User{ID: 23})
	reader.GetJSON("/admin/settings").AssertOK()
	reader.PutJSON("/admin/settings", map[string]any{}).AssertForbidden()
	if !base.Site.ShowActiveUsers || !base.Site.ShowPopularPosts || !base.Site.ShowLatestComments {
		t.Fatal("request settings leaked into shared services")
	}
}

func TestDisabledSidebarSkipsQueriesWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	sidebar, err := models.LoadHomeSidebar(client.Context(), models.SiteSetting{})
	if err != nil {
		t.Fatal(err)
	}
	if sidebar.Visibility != (models.SidebarVisibility{}) {
		t.Fatalf("unexpected visible module: %+v", sidebar.Visibility)
	}
	if sidebar.ActiveUsers == nil || sidebar.PopularPosts == nil || sidebar.LatestComments == nil ||
		len(sidebar.ActiveUsers)+len(sidebar.PopularPosts)+len(sidebar.LatestComments) != 0 {
		t.Fatalf("disabled modules must return empty arrays: %+v", sidebar)
	}
}

func TestSidebarSettingsControlHomeAndArticleData(t *testing.T) {
	client := tests.New(t)
	actor := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	post := client.Create(factories.Post.For("user", actor))
	comment := client.Create(factories.Comment.For("post", post).For("user", actor), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
	})
	admin := client.ActingAs(&actor)
	admin.GetJSON("/admin/settings").AssertOK().
		AssertJSONPath("settings.show_active_users", true).
		AssertJSONPath("settings.show_popular_posts", true).
		AssertJSONPath("settings.show_latest_comments", true)
	modules := []struct {
		field string
		key   string
		id    int64
	}{
		{"show_active_users", "active_users", actor.ID},
		{"show_popular_posts", "popular_posts", post.ID},
		{"show_latest_comments", "latest_comments", comment.ID},
	}
	for mask := range 8 {
		form := map[string]any{
			"name": "站点", "description": "说明", "indexable": true,
			"registration_open": true, "version": mask + 1,
		}
		for i, module := range modules {
			form[module.field] = mask&(1<<i) != 0
		}
		admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
		expected := db.Values{"id": 1, "version": mask + 2}
		for i, module := range modules {
			expected[module.field] = mask&(1<<i) != 0
		}
		client.AssertDatabaseHas("site_settings", expected)
		for _, page := range []struct{ path, component string }{
			{"/", "Posts/Index"},
			{fmt.Sprintf("/posts/%d", post.ID), "Posts/Show"},
		} {
			response := client.Get(page.path).AssertOK().AssertInertia(page.component)
			for i, module := range modules {
				enabled := mask&(1<<i) != 0
				response.AssertProp("sidebar.visibility."+module.key, enabled)
				if enabled {
					response.AssertProp("sidebar."+module.key+".0.id", module.id)
				} else {
					response.AssertProp("sidebar."+module.key, []any{})
				}
			}
		}
	}
}

func TestSidebarSettingsPreserveOmittedFieldsAndRejectStaleWrites(t *testing.T) {
	client := tests.New(t)
	actor := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&actor)
	form := map[string]any{
		"name": "站点", "description": "说明", "indexable": true, "registration_open": true,
		"version": 1, "show_active_users": false, "show_popular_posts": true, "show_latest_comments": false,
	}
	admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
	form["version"] = 2
	for _, field := range []string{"show_active_users", "show_popular_posts", "show_latest_comments"} {
		delete(form, field)
	}
	admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
	form["show_active_users"], form["show_latest_comments"] = true, true
	admin.PutJSON("/admin/settings", form).AssertConflict()
	client.AssertDatabaseHas("site_settings", db.Values{
		"id": 1, "version": 3, "show_active_users": false, "show_popular_posts": true, "show_latest_comments": false,
	})
	form["version"] = 3
	delete(form, "show_latest_comments")
	admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
	client.AssertDatabaseHas("site_settings", db.Values{
		"id": 1, "version": 4, "show_active_users": true, "show_popular_posts": true, "show_latest_comments": false,
	})
}

func TestSidebarSettingsRecheckRevokedAuthority(t *testing.T) {
	client := tests.New(t)
	actor := client.Create(factories.User)
	services.From(client.Context()).LoadAdminAccess = func(context.Context, *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: actor.ID, Permissions: []string{"settings.view", "settings.manage"}}, nil
	}
	client.ActingAs(&actor).PutJSON("/admin/settings", map[string]any{
		"name": "权限已失效", "description": "说明", "indexable": true, "registration_open": true,
		"version": 1, "show_active_users": false, "show_popular_posts": false, "show_latest_comments": false,
	}).AssertForbidden()
	client.AssertDatabaseHas("site_settings", db.Values{
		"id": 1, "version": 1, "show_active_users": true, "show_popular_posts": true, "show_latest_comments": true,
	})
}
