package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/models"
	"app/services"
	"app/support/crawler"
)

func TestCrawlerAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/admin/crawlers").AssertRedirect("/admin/login")
	client.GetJSON("/admin/crawlers").AssertUnauthorized()
	client.PostJSON("/admin/crawlers", nil).AssertUnauthorized()
	member := client.ActingAs(&models.User{ID: 90, EmailVerifiedAt: new(client.Now())})
	member.GetJSON("/admin/crawlers").AssertForbidden()
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, user *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: user.ID, Permissions: []string{"crawlers.view"}}, nil
	}
	for _, path := range []string{"/admin/crawlers", "/admin/crawlers/1/runs", "/admin/crawlers/1/previews", "/admin/crawlers/1/articles/2/imports"} {
		member.PostJSON(path, nil).AssertForbidden()
	}
	member.GetJSON("/admin/crawlers/create").AssertForbidden()
	member.PutJSON("/admin/crawlers/1", nil).AssertForbidden()
	member.DeleteJSON("/admin/crawlers/1", nil).AssertForbidden()
	admin := client.ActingAs(&models.User{ID: 91, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.Get("/admin/crawlers/create").AssertOK().AssertInertia("Admin/CrawlerEditor").AssertProp("source", nil)
	admin.PostJSON("/admin/crawlers", nil).AssertUnprocessable().AssertInvalid("name", "start_url", "version")
	input := map[string]any{"name": "采集测试", "start_url": "http://127.0.0.1", "mode": "article", "title_selector": "h1", "body_selector": "article", "max_pages": 1, "max_articles": 5, "delay_ms": 500, "version": 1}
	admin.PostJSON("/admin/crawlers", input).AssertUnprocessable().AssertInvalid("start_url")
	input["start_url"] = "https://example.com/one"
	input["body_selector"] = "["
	admin.PostJSON("/admin/crawlers", input).AssertUnprocessable().AssertInvalid("body_selector")
	input["body_selector"] = "article"
	input["name"] = strings.Repeat("字", 121)
	admin.PostJSON("/admin/crawlers", input).AssertUnprocessable().AssertInvalid("name")
	admin.PutJSON("/admin/crawlers/0", nil).AssertNotFound()
	admin.PostJSON("/admin/crawlers/1/runs", nil).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/crawlers/1/runs/2", nil).AssertUnprocessable().AssertInvalid("version")
	admin.DeleteJSON("/admin/crawlers/1/runs/2", nil).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/crawlers/1/articles/2", nil).AssertUnprocessable().AssertInvalid("title", "body", "version")
	admin.PostJSON("/admin/crawlers/1/articles/2/imports", map[string]any{"version": 1, "category_id": 0}).AssertUnprocessable().AssertInvalid("category_id")
	input["name"] = "错误" + string(rune(0)) + "名称"
	admin.PostJSON("/admin/crawlers", input).AssertUnprocessable().AssertInvalid("name")
	admin.PostJSON("/admin/crawlers/1/previews", nil).AssertUnprocessable().AssertInvalid("url")
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, user *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: user.ID, Permissions: []string{"crawlers.view", "crawlers.manage"}}, nil
	}
	member.PostJSON("/admin/crawlers/1/articles/2/imports", map[string]any{"version": 1}).AssertForbidden()
}

func TestCrawlerHTTPResponseLimitsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	fake := httpclienttest.New(client)
	fake.Respond("example.com/ok", httpclienttest.Text("<h1>题目</h1><article>内容</article>").WithHeader("Content-Type", "text/html; charset=utf-8"))
	fake.Respond("example.com/large", httpclienttest.Text(strings.Repeat("a", crawler.MaxPageBytes+1)).WithHeader("Content-Type", "text/html"))
	fake.Respond("example.com/file", httpclienttest.Text("{}").WithHeader("Content-Type", "application/json"))
	page, err := services.From(client.Context()).Crawler.Fetch(client.Context(), "https://example.com/list", "/ok")
	if err != nil || !strings.Contains(page.HTML, "题目") {
		t.Fatal(page, err)
	}
	for _, target := range []string{"/large", "/file"} {
		if _, err := services.From(client.Context()).Crawler.Fetch(client.Context(), "https://example.com/list", target); err == nil {
			t.Fatal(target)
		}
	}
	if _, err := services.From(client.Context()).Crawler.Fetch(client.Context(), "https://example.com/list", "http://127.0.0.1/"); err == nil {
		t.Fatal("accepted internal redirect target")
	}
	fake.AssertSentCount(3)
}
