package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestCrawlerCollectionDeduplicationAndDraftImport(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	queuetest.New(client)
	remote := httpclienttest.New(client)
	remote.Respond("example.com/list", httpclienttest.Text(`<div class="posts"><a href="/one">一</a><a href="/one#repeat">重复</a></div><a class="next" href="/list2">下一页</a>`).WithHeader("Content-Type", "text/html"))
	remote.Respond("example.com/list2", httpclienttest.Text(`<div class="posts"><a href="/two">二</a><a href="https://elsewhere.example/article">跨站</a></div>`).WithHeader("Content-Type", "text/html"))
	remote.Respond("example.com/one", httpclienttest.Text(`<h1>文章一</h1><article><p>正文一</p><script>alert(1)</script></article>`).WithHeader("Content-Type", "text/html"))
	remote.Respond("example.com/two", httpclienttest.Text(`<h1>文章二</h1><article><p>正文二</p></article>`).WithHeader("Content-Type", "text/html"))
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	source := client.Create(factories.CrawlerSource)
	admin := client.ActingAs(&user)
	base := fmt.Sprintf("/admin/crawlers/%d", source.ID)
	start := func() models.CrawlerRun {
		response := admin.PostJSON(base+"/runs", map[string]any{"version": source.Version}).AssertCreated().AssertJSONMissingPath("dispatch_token").AssertJSONMissingPath("state").JSON[models.CrawlerRun]()
		run, err := model.Find[models.CrawlerRun](client.Context(), response.ID)
		if err != nil {
			t.Fatal(err)
		}
		return run
	}
	run := start()
	admin.PostJSON(base+"/runs", map[string]any{"version": source.Version}).AssertConflict()
	for i := 0; i < 4; i++ {
		attempt := client.Attempt(jobs.CrawlArticles{RunID: run.ID, Token: run.DispatchToken})
		if i < 3 {
			attempt.AssertReleasedAfter(500 * time.Millisecond)
		} else {
			attempt.AssertSucceeded()
		}
		client.Travel(time.Second)
	}
	admin.GetJSON(base+fmt.Sprintf("/runs/%d", run.ID)).AssertOK().AssertJSONPath("run.status", "completed").AssertJSONPath("run.saved_count", 2).AssertJSONPath("run.discovered_count", 2)
	client.AssertDatabaseCount("crawled_articles", 2)
	remote.AssertSentCount(4)
	articles, err := model.Query[models.CrawledArticle]().WhereEq("source_id", source.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	first := articles[0]
	path := base + fmt.Sprintf("/articles/%d", first.ID)
	admin.GetJSON(path).AssertOK()
	admin.PutJSON(path, map[string]any{"title": "审核后的标题", "body": "<p>审核后的正文</p><script>alert(1)</script>", "summary": "审核摘要", "version": 1}).AssertOK().AssertJSONPath("version", 2).AssertJSONPath("body", "<p>审核后的正文</p>")
	repeated := start()
	for i := 0; i < 4; i++ {
		if _, _, err := actions.CrawlStep(client.Context(), repeated.ID, repeated.DispatchToken); err != nil {
			t.Fatal(err)
		}
		client.Travel(time.Second)
	}
	client.AssertDatabaseCount("crawled_articles", 2)
	admin.GetJSON(base+fmt.Sprintf("/runs/%d", repeated.ID)).AssertOK().AssertJSONPath("run.skipped_count", 2)
	imported := admin.PostJSON(path+"/imports", map[string]any{"version": 2}).AssertOK().JSON[struct {
		PostID int64 `json:"post_id"`
	}]()
	client.AssertDatabaseHas("posts", db.Values{"id": imported.PostID, "title": "审核后的标题", "status": "draft", "body_format": "html", "user_id": user.ID})
	admin.PostJSON(path+"/imports", map[string]any{"version": 2}).AssertOK().AssertJSONPath("post_id", imported.PostID)
	client.AssertDatabaseCount("posts", 1)
	admin.DeleteJSON(path, map[string]any{"version": 3}).AssertUnprocessable()
	admin.GetJSON(base+"/articles?status=imported").AssertOK().AssertJSONPath("articles.total", 1)
	rollback := errors.New("rollback import")
	err = db.Transaction(admin.Context(), func(ctx context.Context) error {
		if _, err := actions.ImportCrawledArticle(ctx, source.ID, articles[1].ID, 1, nil); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("posts", 1)
	client.AssertDatabaseHas("crawled_articles", db.Values{"id": articles[1].ID, "imported_at": nil})
	other := client.Create(factories.CrawlerSource)
	admin.GetJSON(fmt.Sprintf("/admin/crawlers/%d/articles/%d", other.ID, first.ID)).AssertNotFound()
	admin.PostJSON(fmt.Sprintf("/admin/crawlers/%d/articles/%d/imports", other.ID, first.ID), map[string]any{"version": 1}).AssertNotFound()
}

func TestCrawlerCancelResumeAndStaleQueueGeneration(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	queuetest.New(client)
	remote := httpclienttest.New(client)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	source := client.Create(factories.CrawlerSource)
	admin := client.ActingAs(&user)
	run, err := actions.StartCrawler(admin.Context(), source.ID, source.Version)
	if err != nil {
		t.Fatal(err)
	}
	oldToken := run.DispatchToken
	path := fmt.Sprintf("/admin/crawlers/%d/runs/%d", source.ID, run.ID)
	admin.DeleteJSON(path, map[string]any{"version": run.Version}).AssertOK().AssertJSONPath("status", "canceled")
	client.Attempt(jobs.CrawlArticles{RunID: run.ID, Token: oldToken}).AssertSucceeded()
	remote.AssertNothingSent()
	admin.PutJSON(path, map[string]any{"version": run.Version + 1}).AssertOK().AssertJSONPath("status", "queued")
	fresh, err := model.Find[models.CrawlerRun](client.Context(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.DispatchToken == oldToken {
		t.Fatal("resume reused dispatch token")
	}
	client.Attempt(jobs.CrawlArticles{RunID: run.ID, Token: oldToken}).AssertSucceeded()
	if err := actions.FailCrawlerRun(client.Context(), run.ID, oldToken); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("crawler_runs", db.Values{"id": run.ID, "status": "queued", "dispatch_token": fresh.DispatchToken})
	admin.DeleteJSON(path, map[string]any{"version": fresh.Version - 1}).AssertConflict()
	admin.DeleteJSON(fmt.Sprintf("/admin/crawlers/%d", source.ID), map[string]any{"version": source.Version}).AssertConflict()
	remote.AssertNothingSent()
	client.AssertDatabaseCount("crawled_articles", 0)
}

func TestCrawlerCanceledDuringRequestDoesNotSaveResponse(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	queuetest.New(client)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	source := client.Create(factories.CrawlerSource, func(source *models.CrawlerSource) {
		source.Rules.V.Mode = "article"
		source.Rules.V.StartURL = "https://example.com/one"
	})
	admin := client.ActingAs(&user)
	run, err := actions.StartCrawler(admin.Context(), source.ID, source.Version)
	if err != nil {
		t.Fatal(err)
	}
	remote := httpclienttest.New(client).Respond("example.com/one", httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
		current, err := model.Find[models.CrawlerRun](client.Context(), run.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := actions.ChangeCrawlerRun(admin.Context(), source.ID, run.ID, current.Version, false); err != nil {
			t.Fatal(err)
		}
		return httpclienttest.Text("<h1>已取消的文章</h1><article><p>不应保存的正文</p></article>").WithHeader("Content-Type", "text/html")
	}))
	client.Attempt(jobs.CrawlArticles{RunID: run.ID, Token: run.DispatchToken}).AssertSucceeded()
	remote.AssertSentCount(1)
	client.AssertDatabaseCount("crawled_articles", 0)
	client.AssertDatabaseHas("crawler_runs", db.Values{"id": run.ID, "status": "canceled", "saved_count": 0})
}
