package pages

import (
	"testing"
	"time"

	"app/models"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
)

func TestPageContentPreservesOptionalFieldsAndPublication(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync", "OTEL_SDK_DISABLED": "true",
	})).FreezeSecond()
	page := models.Page{BodyFormat: "html", Status: models.PageDraft, Summary: "旧摘要", SEOTitle: "旧搜索标题", SEODescription: "旧描述", SEONoindex: true}
	form := Input{Title: " 关于我们 ", Slug: "about", Body: `<p>正文<strong>内容</strong></p><script>alert(1)</script>`}
	if err := fill(client.Context(), &page, form); err != nil {
		t.Fatal(err)
	}
	if page.Body != `<p>正文<strong>内容</strong></p>` || page.Title != "关于我们" || page.PublishedAt != nil {
		t.Fatalf("invalid draft: %#v", page)
	}
	if page.Summary != "旧摘要" || page.SEOTitle != "旧搜索标题" || page.SEODescription != "旧描述" || !page.SEONoindex {
		t.Fatal("omitted fields overwritten")
	}
	form.Status = new(models.PagePublished)
	form.Summary, form.SEOTitle, form.SEODescription = validation.Sometimes[*string]{Present: true}, validation.Sometimes[*string]{Present: true}, validation.Sometimes[*string]{Present: true}
	form.SEONoindex = new(false)
	if err := fill(client.Context(), &page, form); err != nil {
		t.Fatal(err)
	}
	if page.PublishedAt == nil || page.Summary != "" || page.SEOTitle != "" || page.SEODescription != "" || page.SEONoindex {
		t.Fatalf("failed to publish or clear optional fields: %#v", page)
	}
	published := *page.PublishedAt
	client.Travel(time.Hour)
	form.Status = new(models.PageDraft)
	if err := fill(client.Context(), &page, form); err != nil {
		t.Fatal(err)
	}
	form.Status = new(models.PagePublished)
	if err := fill(client.Context(), &page, form); err != nil {
		t.Fatal(err)
	}
	if !page.PublishedAt.Equal(published) {
		t.Fatal("first publication timestamp changed")
	}
}
