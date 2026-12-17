package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
	"context"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"net/url"
	"testing"
	"time"
)

func TestAdminAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/admin/login").AssertOK().AssertInertia("Admin/Login").AssertMeta("robots", "noindex, nofollow").AssertHeader("Cache-Control", "private, no-store")
	writer := client.ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 23, Name: "作者"})
	for _, path := range []string{"/admin", "/admin/posts", "/admin/posts/create", "/admin/posts/1/edit", "/admin/categories", "/admin/navigation", "/admin/settings", "/admin/users", "/admin/account"} {
		client.Get(path).AssertRedirect("/admin/login")
		client.GetJSON(path).AssertUnauthorized()
		writer.Get(path).AssertForbidden()
	}
	for _, path := range []string{"/admin/posts", "/admin/categories", "/admin/navigation"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		writer.PostJSON(path, map[string]any{}).AssertForbidden()
		writer.DeleteJSON(path+"/1", map[string]any{"version": 1}).AssertForbidden()
	}
	for _, path := range []string{"/admin/settings", "/admin/users/1", "/admin/account/password"} {
		client.PutJSON(path, map[string]any{}).AssertUnauthorized()
		writer.PutJSON(path, map[string]any{}).AssertForbidden()
	}
	admin := client.ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 42, Name: "管理员", IsAdmin: true})
	admin.Get("/admin/login").AssertRedirect("/admin")
	admin.PutJSON("/admin/settings", map[string]any{"name": "站点"}).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/settings", map[string]any{"name": "站点", "description": "描述", "indexable": true, "registration_open": true, "version": 1, "image": "javascript:alert(1)"}).AssertUnprocessable().AssertInvalid("image")
	admin.DeleteJSON("/admin/posts/1").AssertUnprocessable().AssertInvalid("version")
	client.PostJSON("/admin/login", map[string]any{"email": "invalid", "password": "x"}).AssertUnprocessable().AssertInvalid("email")
}

func TestAdminPagesAndGlobalPostManagement(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	author := client.Create(factories.User)
	draft := client.Create(factories.Post.For("user", author), func(post *models.Post) { post.Status = models.PostDraft })
	admin := client.ActingAs(&adminUser)
	admin.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard").AssertProp("stats.all", 1)
	admin.Get("/admin/posts").AssertOK().AssertInertia("Admin/Posts").AssertProp("posts.total", 1).AssertProp("posts.data.0.id", draft.ID)
	admin.Get("/admin/posts?status=published").AssertOK().AssertInertia("Admin/Posts").AssertProp("posts.total", 0)
	for path, component := range map[string]string{"/admin/posts/create": "Admin/PostEditor", "/admin/categories": "Admin/Categories", "/admin/navigation": "Admin/Navigation", "/admin/settings": "Admin/Settings", "/admin/users": "Admin/Users", "/admin/account": "Admin/Account"} {
		admin.Get(path).AssertOK().AssertInertia(component)
	}
	path := fmt.Sprintf("/admin/posts/%d", draft.ID)
	publicPath := fmt.Sprintf("/posts/%d", draft.ID)
	client.Get(publicPath).AssertNotFound()
	admin.Get(publicPath).AssertOK().AssertMeta("robots", "noindex, nofollow")
	admin.Get(path+"/edit").AssertOK().AssertInertia("Admin/PostEditor").AssertProp("post.id", draft.ID)
	admin.Put(path, url.Values{"title": {"管理员校对"}, "body": {"更新的正文"}, "version": {fmt.Sprint(draft.Version)}}).AssertRedirect(path + "/edit")
	client.AssertDatabaseHas("posts", db.Values{"id": draft.ID, "user_id": author.ID, "title": "管理员校对", "version": draft.Version + 1})
	admin.DeleteJSON(path, map[string]any{"version": draft.Version}).AssertConflict()
	admin.Post(path, url.Values{"_method": {"DELETE"}, "version": {fmt.Sprint(draft.Version + 1)}}).AssertRedirect("/admin/posts")
	client.AssertModelMissing(&draft)
}

func TestAdminLoginRejectsAuthorsAndLogoutReturnsToAdminLogin(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	client.From("/admin/login").Post("/admin/login", url.Values{"email": {author.Email}, "password": {"password"}}).AssertRedirect("/admin/login").AssertInvalid("email").AssertGuest()
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin").AssertAuthenticatedAs(&admin)
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login").AssertGuest()
}

func TestAdminSettingsPersistAndUpdatePublicDiscovery(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&adminUser)
	services.From(client.Context()).SEO.BaseURL = "https://site.example.com"
	form := map[string]any{"name": "新的博客", "description": "新的描述", "image": "https://example.com/share.jpg", "footer_text": "你好，世界", "indexable": false, "registration_open": false, "version": 1}
	admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
	client.AssertDatabaseHas("site_settings", db.Values{"id": 1, "version": 2, "configured": true, "indexable": false, "registration_open": false})
	client.Get("/").AssertOK().AssertMeta("og:site_name", "新的博客").AssertMeta("robots", "noindex, nofollow").AssertInertia("Posts/Index").AssertProp("site.name", "新的博客").AssertProp("site.footer_text", "你好，世界")
	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /")
	client.Get("/sitemap.xml").AssertNotFound()
	client.Get("/register").AssertForbidden()
	client.PostJSON("/register", map[string]any{"name": "新用户", "email": "new@example.com", "password": "password", "password_confirmation": "password"}).AssertForbidden()
	admin.PutJSON("/admin/settings", form).AssertConflict()
	form["version"], form["indexable"], form["registration_open"] = 2, true, true
	admin.PutJSON("/admin/settings", form).AssertRedirect("/admin/settings")
	client.Get("/sitemap-pages.xml").AssertOK().AssertSee("https://site.example.com/")
	client.Get("/register").AssertOK()
	if services.From(client.Context()).SEO.Name == "新的博客" {
		t.Fatal("request settings leaked into shared services")
	}
}

func TestAdminRoleChangesRequirePasswordVersionAndProtectOwnAccount(t *testing.T) {
	client := tests.New(t)
	actor := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	target := client.Create(factories.User)
	admin := client.ActingAs(&actor)
	path := fmt.Sprintf("/admin/users/%d", target.ID)
	input := map[string]any{"is_admin": true, "version": target.AdminVersion, "current_password": "wrong"}
	admin.PutJSON(path, input).AssertUnprocessable().AssertInvalid("current_password")
	input["current_password"] = "password"
	admin.PutJSON(path, input).AssertRedirect("/admin/users")
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "is_admin": true, "admin_version": target.AdminVersion + 1})
	input["is_admin"] = false
	admin.PutJSON(path, input).AssertConflict()
	input["version"] = actor.AdminVersion
	admin.PutJSON(fmt.Sprintf("/admin/users/%d", actor.ID), input).AssertConflict()
	input["version"] = target.AdminVersion + 1
	admin.PutJSON(path, input).AssertRedirect("/admin/users")
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "is_admin": false})
	updated, err := model.Find[models.User](client.Context(), actor.ID)
	if err != nil || !updated.IsAdmin {
		t.Fatalf("actor lost admin access: %v", err)
	}
}

func TestAdminPasswordChangeRequiresCurrentPasswordAndConfirmation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	admin.PutJSON("/admin/account/password", map[string]any{"current_password": "wrong", "password": "new-password", "password_confirmation": "new-password"}).AssertUnprocessable().AssertInvalid("current_password")
	admin.PutJSON("/admin/account/password", map[string]any{"current_password": "password", "password": "new-password", "password_confirmation": "different"}).AssertUnprocessable().AssertInvalid("password")
	admin.PutJSON("/admin/account/password", map[string]any{"current_password": "password", "password": "new-password", "password_confirmation": "new-password"}).AssertRedirect("/admin/account")
	client.Post("/admin/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertRedirect("/admin").AssertAuthenticatedAs(&user)
}

func TestRuntimeSiteSettingsRemainRequestScopedWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	base := services.From(client.Context())
	originalName := base.SEO.Name
	base.SEO.BaseURL = "https://site.example.com"
	base.LoadSiteSettings = func(context.Context) (models.SiteSetting, error) {
		return models.SiteSetting{ID: 1, Name: "后台配置的博客", Description: "后台描述", Configured: true, Indexable: false, RegistrationOpen: false, Version: 2}, nil
	}
	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /").AssertDontSee("Sitemap:")
	client.Get("/sitemap-pages.xml").AssertNotFound()
	client.Get("/login").AssertOK().AssertTitle("登录 · 后台配置的博客").AssertInertia("Auth/Login").AssertProp("site.registration_open", false)
	client.Get("/register").AssertForbidden()
	client.PostJSON("/register", map[string]any{}).AssertForbidden()
	if base.SEO.Name != originalName {
		t.Fatal("request settings changed the shared service")
	}
	base.LoadSiteSettings = func(context.Context) (models.SiteSetting, error) {
		return models.SiteSetting{ID: 1, Name: "允许收录的博客", Description: "描述", Configured: true, Indexable: true, RegistrationOpen: true, Version: 3}, nil
	}
	client.Get("/robots.txt").AssertOK().AssertSee("Sitemap: https://site.example.com/sitemap.xml").AssertDontSee("Disallow: /")
	client.Get("/register").AssertOK().AssertTitle("注册 · 允许收录的博客")
}
