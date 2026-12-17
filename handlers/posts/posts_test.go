package posts

import (
	"errors"
	"strings"
	"testing"
	"time"

	"app/models"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func TestPostInputSanitizesContentAndPreservesFirstPublication(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{}, laraveltest.Env(map[string]string{"DATABASE_URL": "", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync", "OTEL_SDK_DISABLED": "true"}))
	client.FreezeSecond()
	format, status, summary := "html", models.PostDraft, "摘要"
	post := models.Post{BodyFormat: "plain", Category: "随笔"}
	input := StorePost{Title: "标题", Body: `<h2>标题</h2><p><strong>正文</strong></p><script>bad()</script>`, BodyFormat: &format, Status: &status, Summary: validation.Sometimes[*string]{Present: true, Value: &summary}}
	if err := fillPost(client.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.PublishedAt != nil || post.Status != models.PostDraft || strings.Contains(post.Body, "script") || post.Summary != summary {
		t.Fatalf("unexpected draft: %#v", post)
	}
	status = models.PostPublished
	input.Summary = validation.Sometimes[*string]{Present: true}
	if err := fillPost(client.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.PublishedAt == nil || post.Summary != "" {
		t.Fatalf("publication or summary clearing failed: %#v", post)
	}
	firstPublication := *post.PublishedAt
	client.Travel(time.Hour)
	if err := fillPost(client.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if !post.PublishedAt.Equal(firstPublication) {
		t.Fatal("editing changed the original publication date")
	}
	status = models.PostDraft
	if err := fillPost(client.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.Status != models.PostDraft {
		t.Fatal("article was not withdrawn")
	}
}

func TestPostInputRejectsEmptyAndOversizedRichText(t *testing.T) {
	for _, body := range []string{"<p><br></p>", "<p>&nbsp;</p>", "<p>" + strings.Repeat("字", 60001) + "</p>"} {
		format := "html"
		post := models.Post{Status: models.PostDraft}
		err := fillPost(t.Context(), &post, StorePost{Title: "标题", Body: body, BodyFormat: &format})
		invalid, ok := errors.AsType[*web.InputError](err)
		if !ok || invalid.Fields[0].Field != "body" {
			t.Fatalf("expected a body validation error, got %v", err)
		}
	}
}

func TestPostInputSEOFieldsPreserveOmittedAndClearExplicitValues(t *testing.T) {
	post := models.Post{Status: models.PostDraft, SEOTitle: "旧标题", SEODescription: "旧描述", SEONoindex: true}
	input := StorePost{Title: "标题", Body: "正文"}
	if err := fillPost(t.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.SEOTitle != "旧标题" || post.SEODescription != "旧描述" || !post.SEONoindex {
		t.Fatal("omitted SEO fields were overwritten")
	}
	title, description, noindex := " 新标题 ", " 新描述 ", false
	input.SEOTitle = validation.Sometimes[*string]{Present: true, Value: &title}
	input.SEODescription = validation.Sometimes[*string]{Present: true, Value: &description}
	input.SEONoindex = &noindex
	if err := fillPost(t.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.SEOTitle != "新标题" || post.SEODescription != "新描述" || post.SEONoindex {
		t.Fatalf("SEO update failed: %#v", post)
	}
	input.SEOTitle = validation.Sometimes[*string]{Present: true}
	input.SEODescription = validation.Sometimes[*string]{Present: true}
	if err := fillPost(t.Context(), &post, input); err != nil {
		t.Fatal(err)
	}
	if post.SEOTitle != "" || post.SEODescription != "" {
		t.Fatal("explicit clearing was ignored")
	}
}
