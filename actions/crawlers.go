package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"html"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/support/crawler"
	"app/support/richtext"
)

type CrawlerInput struct {
	Name    string
	Rules   crawler.Rules
	Enabled bool
	Version int64
}

type CrawledInput struct {
	Title, Body, Summary string
	Version              int64
}

func SaveCrawler(ctx context.Context, id int64, input CrawlerInput) (models.CrawlerSource, error) {
	if field, err := input.Rules.Validate(); err != nil {
		return models.CrawlerSource{}, crawlerInvalid(field, err.Error())
	}
	input.Rules.StartURL, _ = crawler.NormalizeURL(input.Rules.StartURL)
	if strings.TrimSpace(input.Name) == "" || utf8.RuneCountInString(input.Name) > 120 || strings.ContainsFunc(input.Name, unicode.IsControl) {
		return models.CrawlerSource{}, crawlerInvalid("name", lang.Text("crawlers.name_invalid"))
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.CrawlerSource, error) {
		if _, err := lockCrawlerUser(ctx, nil, "crawlers.manage"); err != nil {
			return models.CrawlerSource{}, err
		}
		source := models.CrawlerSource{Version: 1}
		if id != 0 {
			var err error
			source, err = model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, id)
			if err != nil {
				return source, err
			}
			if source.Version != input.Version {
				return source, crawlerConflict()
			}
			source.Version++
		}
		source.Name, source.Rules.V, source.Enabled = strings.TrimSpace(input.Name), input.Rules, input.Enabled
		if id == 0 {
			err := model.Create(ctx, &source)
			return source, err
		}
		saveErr := model.Save(ctx, &source)
		return source, saveErr
	})
}

func DeleteCrawler(ctx context.Context, id, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := lockCrawlerUser(ctx, nil, "crawlers.manage"); err != nil {
			return err
		}
		source, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if source.Version != version {
			return crawlerConflict()
		}
		if err := noActiveCrawl(ctx, id, 0); err != nil {
			return err
		}
		return model.Delete(ctx, &source)
	})
}

func StartCrawler(ctx context.Context, sourceID, version int64) (models.CrawlerRun, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.CrawlerRun, error) {
		actor, err := lockCrawlerUser(ctx, nil, "crawlers.manage")
		if err != nil {
			return models.CrawlerRun{}, err
		}
		source, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, sourceID)
		if err != nil {
			return models.CrawlerRun{}, err
		}
		if source.Version != version {
			return models.CrawlerRun{}, crawlerConflict()
		}
		if !source.Enabled {
			return models.CrawlerRun{}, crawlerInvalid("source", lang.Text("crawlers.disabled"))
		}
		if err := noActiveCrawl(ctx, sourceID, 0); err != nil {
			return models.CrawlerRun{}, err
		}
		if field, err := source.Rules.V.Validate(); err != nil {
			return models.CrawlerRun{}, crawlerInvalid(field, err.Error())
		}
		state := crawler.State{NextURL: source.Rules.V.StartURL, SeenPages: []string{}, ArticleURLs: []string{}}
		if source.Rules.V.Mode == "article" {
			state.NextURL = ""
			state.ArticleURLs = []string{source.Rules.V.StartURL}
		}
		run := models.CrawlerRun{SourceID: sourceID, RequestedBy: &actor.ID, Rules: source.Rules, State: db.JSON[crawler.State]{V: state}, DispatchToken: str.Random(40), Status: models.CrawlQueued, AvailableAt: date.Now(ctx), Version: 1, Logs: db.JSON[[]models.CrawlLog]{V: []models.CrawlLog{}}, DiscoveredCount: len(state.ArticleURLs)}
		if err := model.Create(ctx, &run); err != nil {
			return run, err
		}
		return run, nil
	})
}

func ChangeCrawlerRun(ctx context.Context, sourceID, id, version int64, resume bool) (models.CrawlerRun, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.CrawlerRun, error) {
		actor, err := lockCrawlerUser(ctx, nil, "crawlers.manage")
		if err != nil {
			return models.CrawlerRun{}, err
		}
		source, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, sourceID)
		if err != nil {
			return models.CrawlerRun{}, err
		}
		run, err := model.Query[models.CrawlerRun]().WhereEq("source_id", sourceID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return run, err
		}
		if run.Version != version {
			return run, crawlerConflict()
		}
		if !resume {
			if !run.Active() {
				return run, crawlerConflict()
			}
			run.Status, run.FinishedAt = models.CrawlCanceled, new(date.Now(ctx))
		} else {
			if !source.Enabled {
				return run, crawlerInvalid("source", lang.Text("crawlers.disabled"))
			}
			if run.Status == models.CrawlCompleted || run.Status == models.CrawlPartial || (run.Status == models.CrawlRunning && run.LeaseExpiresAt != nil && run.LeaseExpiresAt.After(date.Now(ctx))) {
				return run, crawlerConflict()
			}
			if run.State.V.NextURL == "" && run.State.V.Cursor >= len(run.State.V.ArticleURLs) {
				return run, crawlerInvalid("run", lang.Text("crawlers.run_finished"))
			}
			if err := noActiveCrawl(ctx, sourceID, id); err != nil {
				return run, err
			}
			run.Status, run.FinishedAt, run.RequestedBy = models.CrawlQueued, nil, &actor.ID
			run.AvailableAt = date.Now(ctx)
			run.DispatchToken = str.Random(40)
		}
		run.LeaseToken, run.LeaseExpiresAt = "", nil
		run.Version++
		saveErr := model.Save(ctx, &run)
		return run, saveErr
	})
}

func SaveCrawledArticle(ctx context.Context, sourceID, id int64, input CrawledInput) (models.CrawledArticle, error) {
	body := richtext.Sanitize(input.Body)
	if err := validateCrawled(input.Title, body, input.Summary); err != nil {
		return models.CrawledArticle{}, err
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.CrawledArticle, error) {
		if _, err := lockCrawlerUser(ctx, nil, "crawlers.manage"); err != nil {
			return models.CrawledArticle{}, err
		}
		if _, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, sourceID); err != nil {
			return models.CrawledArticle{}, err
		}
		article, err := model.Query[models.CrawledArticle]().WhereEq("source_id", sourceID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return article, err
		}
		if article.Version != input.Version {
			return article, crawlerConflict()
		}
		if article.ImportedAt != nil {
			return article, crawlerInvalid("article", lang.Text("crawlers.imported_locked"))
		}
		article.Title, article.Body, article.Summary = strings.TrimSpace(input.Title), body, strings.TrimSpace(input.Summary)
		article.Version++
		saveErr := model.Save(ctx, &article)
		return article, saveErr
	})
}

func DeleteCrawledArticle(ctx context.Context, sourceID, id, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := lockCrawlerUser(ctx, nil, "crawlers.manage"); err != nil {
			return err
		}
		if _, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, sourceID); err != nil {
			return err
		}
		article, err := model.Query[models.CrawledArticle]().WhereEq("source_id", sourceID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if article.Version != version {
			return crawlerConflict()
		}
		if article.ImportedAt != nil {
			return crawlerInvalid("article", lang.Text("crawlers.imported_locked"))
		}
		return model.Delete(ctx, &article)
	})
}

func ImportCrawledArticle(ctx context.Context, sourceID, id, version int64, categoryID *int64) (int64, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (int64, error) {
		actor, err := lockCrawlerUser(ctx, nil, "crawlers.manage", "posts.manage")
		if err != nil {
			return 0, err
		}
		if _, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, sourceID); err != nil {
			return 0, err
		}
		article, err := model.Query[models.CrawledArticle]().WhereEq("source_id", sourceID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return 0, err
		}
		if article.ImportedAt != nil {
			if article.PostID == nil {
				return 0, crawlerInvalid("article", lang.Text("crawlers.imported_post_deleted"))
			}
			return *article.PostID, nil
		}
		if article.Version != version {
			return 0, crawlerConflict()
		}
		categoryQuery := model.Query[models.Category]().SharedLock()
		if categoryID != nil {
			categoryQuery = categoryQuery.WhereEq("id", *categoryID)
		} else {
			categoryQuery = categoryQuery.WhereEq("is_default", true)
		}
		category, err := categoryQuery.First(ctx)
		if db.IsNotFound(err) {
			return 0, crawlerInvalid("category_id", lang.Text("posts.category_missing"))
		}
		if err != nil {
			return 0, err
		}
		sourceURL, err := crawler.NormalizeURL(article.SourceURL)
		if err != nil {
			return 0, crawlerInvalid("article", lang.Text("crawlers.url_invalid"))
		}
		body := richtext.Sanitize(article.Body + "<p>" + html.EscapeString(lang.Text("crawlers.source_credit")) + " <a href=\"" + html.EscapeString(sourceURL) + "\">" + html.EscapeString(sourceURL) + "</a></p>")
		if err := validateCrawled(article.Title, body, article.Summary); err != nil {
			return 0, err
		}
		post := models.Post{UserID: actor.ID, Title: article.Title, Body: body, BodyFormat: "html", Summary: article.Summary, CategoryID: &category.ID, Category: category.Name, Status: models.PostDraft, CommentsEnabled: true, Version: 1}
		if err := model.Create(ctx, &post); err != nil {
			return 0, err
		}
		article.PostID, article.ImportedAt = &post.ID, new(date.Now(ctx))
		article.Version++
		if err := model.Save(ctx, &article); err != nil {
			return 0, err
		}
		return post.ID, nil
	})
}

func lockCrawlerUser(ctx context.Context, userID *int64, permissions ...string) (models.User, error) {
	settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
	if err != nil {
		return models.User{}, err
	}
	if userID == nil {
		current := models.CurrentUser(ctx)
		if current == nil {
			return models.User{}, auth.ErrUnauthenticated
		}
		userID = &current.ID
	}
	user, err := model.Query[models.User]().SharedLock().Find(ctx, *userID)
	if err != nil {
		return user, err
	}
	access, err := models.LoadAdminAccess(db.Writer(ctx), &user)
	if err != nil {
		return user, err
	}
	if settings.RequireEmailVerification && !user.HasVerifiedEmail() {
		return user, web.Errorf(403, "%s", lang.Text("admin.permissions_changed"))
	}
	for _, permission := range permissions {
		if !models.HasAdminPermission(models.WithAdminAccess(ctx, access), &user, permission) {
			return user, web.Errorf(403, "%s", lang.Text("admin.permissions_changed"))
		}
	}
	return user, nil
}

func noActiveCrawl(ctx context.Context, sourceID, except int64) error {
	exists, err := model.Query[models.CrawlerRun]().WhereEq("source_id", sourceID).Where("id", "<>", except).WhereIn("status", []string{models.CrawlQueued, models.CrawlRunning}).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return web.Errorf(409, "%s", lang.Text("crawlers.already_running"))
	}
	return nil
}

func crawlerConflict() error { return web.Errorf(409, "%s", lang.Text("crawlers.stale")) }

func crawlerInvalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func validateCrawled(title, body, summary string) error {
	text := richtext.Render(body, "html").Text
	if strings.ContainsRune(title+body+summary, 0) || strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > 255 || utf8.RuneCountInString(summary) > 300 || text == "" || utf8.RuneCountInString(text) > 60000 || utf8.RuneCountInString(body) > 200000 {
		return crawlerInvalid("body", lang.Text("crawlers.content_invalid"))
	}
	return nil
}

func crawlHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
