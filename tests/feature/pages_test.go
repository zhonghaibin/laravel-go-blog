package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestPageManagementAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/admin/pages").AssertRedirect("/admin/login")
	client.Get("/admin/pages/123").AssertRedirect("/admin/login")
	client.GetJSON("/admin/pages").AssertUnauthorized()
	client.GetJSON("/admin/pages/123").AssertUnauthorized()
	client.PostJSON("/admin/pages", nil).AssertUnauthorized()
	client.PutJSON("/admin/pages/123", nil).AssertUnauthorized()
	client.DeleteJSON("/admin/pages/123").AssertUnauthorized()
	for _, user := range []models.User{
		{ID: 42, EmailVerifiedAt: new(client.Now())}, {ID: 43, IsAdmin: true},
	} {
		member := client.ActingAs(&user)
		member.GetJSON("/admin/pages").AssertForbidden()
		member.GetJSON("/admin/pages/123").AssertForbidden()
		member.PostJSON("/admin/pages", nil).AssertForbidden()
		member.PutJSON("/admin/pages/123", nil).AssertForbidden()
		member.DeleteJSON("/admin/pages/123").AssertForbidden()
	}
	admin := client.ActingAs(&models.User{ID: 44, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	for i, test := range []struct {
		field string
		value any
	}{
		{"title", " "}, {"title", "bad\x00title"}, {"title", strings.Repeat("中", 256)},
		{"slug", "About"}, {"slug", "a/b"}, {"slug", "-about"}, {"slug", "about--us"}, {"slug", strings.Repeat("a", 101)},
		{"body", "<script>alert(1)</script>"}, {"body", "<p><br></p>"}, {"body", "<p>&nbsp;</p>"},
		{"body", "<p>bad\x00text</p>"}, {"body", strings.Repeat("中", 60001)},
		{"body_format", "markdown"}, {"status", "scheduled"},
		{"summary", strings.Repeat("中", 301)}, {"seo_title", strings.Repeat("中", 71)},
		{"seo_description", strings.Repeat("中", 201)}, {"seo_noindex", "invalid"},
	} {
		t.Run(fmt.Sprint(i, "_", test.field), func(t *testing.T) {
			input := map[string]any{"title": "关于我们", "slug": "about", "body": "<p>页面正文</p>"}
			input[test.field] = test.value
			admin.PostJSON("/admin/pages", input).AssertUnprocessable().AssertInvalid(test.field)
		})
	}
	for _, test := range []struct{ field, value string }{
		{"status", "deleted"}, {"search", strings.Repeat("x", 101)}, {"search", "a\x00b"},
		{"page", "0"}, {"page", "01"}, {"page", "invalid"}, {"page", "1000000"},
	} {
		admin.GetJSON("/admin/pages?" + url.Values{test.field: {test.value}}.Encode()).AssertUnprocessable().AssertInvalid(test.field)
	}
	admin.PutJSON("/admin/pages/123", map[string]any{"title": "标题", "slug": "about", "body": "正文"}).AssertUnprocessable().AssertInvalid("version")
	admin.DeleteJSON("/admin/pages/123", nil).AssertUnprocessable().AssertInvalid("version")
	admin.DeleteJSON("/admin/pages/123", map[string]any{"version": 0}).AssertUnprocessable().AssertInvalid("version")
	for _, page := range []string{"0", "-1", "abc", "01", "9223372036854775807"} {
		client.Get("/sitemap-content-pages.xml?page=" + page).AssertNotFound()
	}
	services.From(client.Context()).SEO.Indexable = false
	client.Get("/sitemap-content-pages.xml").AssertNotFound()
}

func TestPagesCanBeCreatedPublishedWithdrawnAndDeleted(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&adminUser)
	page := admin.PostJSON("/admin/pages", map[string]any{
		"title": "关于我们", "slug": "about", "body": `<h2>介绍</h2><p>内容<strong>正文</strong></p><script>alert(1)</script>`,
		"seo_title": "页面搜索标题", "seo_description": "页面搜索描述",
	}).AssertCreated().AssertJSONPath("status", models.PageDraft).AssertJSONPath("published_at", nil).
		AssertJSONPath("body_format", "html").AssertJSONMissingPath("user").AssertJSONMissingPath("user_id").JSON[models.Page]()
	path := fmt.Sprintf("/admin/pages/%d", page.ID)
	client.AssertDatabaseHas("pages", db.Values{"id": page.ID, "user_id": adminUser.ID, "version": 1, "body": `<h2>介绍</h2><p>内容<strong>正文</strong></p>`})
	client.GetJSON(page.Path()).AssertNotFound()
	admin.GetJSON(page.Path()).AssertNotFound()
	admin.GetJSON(path).AssertOK().AssertHeader("Cache-Control", "private, no-store").AssertHeader("X-Robots-Tag", "noindex, nofollow").
		AssertJSONPath("page.version", 1).AssertJSONPath("headings.0.text", "介绍").AssertDontSee("<script>alert(1)</script>")
	input := map[string]any{"title": page.Title, "slug": page.Slug, "body": page.Body, "status": models.PagePublished, "version": page.Version}
	page = admin.PutJSON(path, input).AssertOK().AssertJSONPath("version", 2).AssertJSONPath("seo_title", "页面搜索标题").JSON[models.Page]()
	if page.PublishedAt == nil {
		t.Fatal("published page missing publication time")
	}
	firstPublication := *page.PublishedAt
	client.GetJSON(page.Path()).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("seo.title", "页面搜索标题").AssertJSONPath("seo.description", "页面搜索描述").
		AssertJSONPath("headings.0.text", "介绍").AssertJSONMissingPath("page.version").AssertJSONMissingPath("page.user_id").AssertJSONMissingPath("page.user")
	admin.PutJSON(path, input).AssertConflict()
	admin.DeleteJSON(path, map[string]any{"version": 1}).AssertConflict()
	input["version"], input["slug"] = page.Version, "new-about"
	admin.PutJSON(path, input).AssertUnprocessable().AssertInvalid("slug")
	input["slug"], input["status"] = page.Slug, models.PageDraft
	page = admin.PutJSON(path, input).AssertOK().JSON[models.Page]()
	client.GetJSON(page.Path()).AssertNotFound()
	input["version"], input["status"], input["seo_title"], input["seo_description"] = page.Version, models.PagePublished, "", nil
	page = admin.PutJSON(path, input).AssertOK().AssertJSONPath("seo_title", "").AssertJSONPath("seo_description", "").JSON[models.Page]()
	if page.PublishedAt == nil || !page.PublishedAt.Equal(firstPublication) {
		t.Fatal("republishing changed first publication time")
	}
	client.GetJSON(page.Path()).AssertOK().AssertJSONPath("page.title", "关于我们")
	admin.DeleteJSON(path, map[string]any{"version": page.Version}).AssertNoContent()
	client.AssertModelMissing(&page)
	client.GetJSON(page.Path()).AssertNotFound()
}

func TestPageSlugsPaginationAndSitemapRespectPublication(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	services.From(client.Context()).SEO.BaseURL = "https://site.example.com"
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&adminUser)
	page := client.Create(factories.Page.For("user", adminUser), func(page *models.Page) {
		page.Title, page.Slug, page.Status = "公开页面", "public-page", models.PagePublished
		page.PublishedAt = new(client.Now())
	})
	draft := client.Create(factories.Page.For("user", adminUser), func(page *models.Page) { page.Slug = "draft-page" })
	hidden := client.Create(factories.Page.For("user", adminUser), func(page *models.Page) {
		page.Slug, page.Status, page.SEONoindex, page.PublishedAt = "hidden-page", models.PagePublished, true, new(client.Now())
	})
	form := map[string]any{"title": "冲突页面", "slug": page.Slug, "body": "正文", "status": models.PagePublished}
	admin.PostJSON("/admin/pages", form).AssertUnprocessable().AssertInvalid("slug")
	form["version"] = draft.Version
	admin.PutJSON(fmt.Sprintf("/admin/pages/%d", draft.ID), form).AssertUnprocessable().AssertInvalid("slug")
	client.AssertDatabaseHas("pages", db.Values{"id": draft.ID, "slug": "draft-page", "status": models.PageDraft, "version": draft.Version})
	admin.GetJSON("/admin/pages?status=draft&search=draft-page").AssertOK().AssertJSONPath("pages.total", 1).AssertJSONPath("pages.data.0.id", draft.ID)
	client.GetJSON(hidden.Path()).AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow").AssertJSONPath("seo.robots", "noindex, nofollow")
	shard := fmt.Sprintf("/sitemap-content-pages.xml?page=%d", (page.ID-1)/1000+1)
	client.Get("/sitemap.xml").AssertOK().AssertSee("https://site.example.com" + shard)
	client.Get(shard).AssertOK().AssertSee(page.Path()).AssertDontSee(draft.Path()).AssertDontSee(hidden.Path())
	additional := client.CreateMany(21, factories.Page.For("user", adminUser))
	admin.GetJSON("/admin/pages").AssertOK().AssertJSONCount("pages.data", 20).AssertJSONPath("pages.data.0.id", additional[len(additional)-1].ID)
	admin.GetJSON("/admin/pages?page=2").AssertOK().AssertJSONCount("pages.data", 4)
	if err := model.Delete(client.Context(), &adminUser); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("pages", db.Values{"id": page.ID, "user_id": nil})
	client.GetJSON(page.Path()).AssertOK()
}
