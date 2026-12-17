package actions

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
	"app/support/crawler"
)

type crawlClaim struct {
	Run     models.CrawlerRun
	URL     string
	Listing bool
	Token   string
	Wait    time.Duration
	Done    bool
}

func CrawlStep(ctx context.Context, id int64, dispatchToken string) (time.Duration, bool, error) {
	claim, err := claimCrawlStep(ctx, id, dispatchToken)
	if err != nil {
		return 0, false, err
	}
	if claim.Done {
		return 0, true, nil
	}
	if claim.Wait > 0 {
		return claim.Wait, false, nil
	}
	page, fetchErr := services.From(ctx).Crawler.Fetch(ctx, claim.Run.Rules.V.StartURL, claim.URL)
	var article crawler.Article
	var links []string
	var next string
	if fetchErr == nil {
		if claim.Listing {
			links, next, fetchErr = crawler.Links(page, claim.Run.Rules.V)
		} else {
			article, fetchErr = crawler.Extract(page, claim.Run.Rules.V)
		}
	}
	done, err := finishCrawlStep(ctx, claim, article, links, next, fetchErr)
	return time.Duration(claim.Run.Rules.V.DelayMS) * time.Millisecond, done, err
}

func claimCrawlStep(ctx context.Context, id int64, dispatchToken string) (crawlClaim, error) {
	initial, err := model.Find[models.CrawlerRun](db.Writer(ctx), id)
	if db.IsNotFound(err) {
		return crawlClaim{Done: true}, nil
	}
	if err != nil {
		return crawlClaim{}, err
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (crawlClaim, error) {
		var authorityErr error
		if initial.RequestedBy == nil {
			authorityErr = web.Errorf(403, "%s", lang.Text("crawlers.actor_unavailable"))
		} else {
			_, authorityErr = lockCrawlerUser(ctx, initial.RequestedBy, "crawlers.manage")
		}
		if authorityErr != nil && web.StatusOf(authorityErr) != 403 && !db.IsNotFound(authorityErr) {
			return crawlClaim{}, authorityErr
		}
		source, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, initial.SourceID)
		if db.IsNotFound(err) {
			return crawlClaim{Done: true}, nil
		}
		if err != nil {
			return crawlClaim{}, err
		}
		run, err := model.Query[models.CrawlerRun]().WhereEq("source_id", source.ID).LockForUpdate().Find(ctx, id)
		if db.IsNotFound(err) {
			return crawlClaim{Done: true}, nil
		}
		if err != nil {
			return crawlClaim{}, err
		}
		if !run.Active() || run.DispatchToken != dispatchToken {
			return crawlClaim{Done: true}, nil
		}
		if initial.RequestedBy != nil && run.RequestedBy != nil && *initial.RequestedBy != *run.RequestedBy {
			return crawlClaim{Wait: time.Second}, nil
		}
		if authorityErr != nil || run.RequestedBy == nil || !source.Enabled {
			run.Status, run.ErrorMessage = models.CrawlCanceled, lang.Text("crawlers.actor_unavailable")
			if !source.Enabled {
				run.ErrorMessage = lang.Text("crawlers.disabled")
			}
			run.FinishedAt, run.LeaseExpiresAt, run.LeaseToken = new(date.Now(ctx)), nil, ""
			run.Version++
			return crawlClaim{Done: true}, model.Save(ctx, &run)
		}
		now := date.Now(ctx)
		if run.Status == models.CrawlRunning && run.LeaseExpiresAt != nil && run.LeaseExpiresAt.After(now) {
			return crawlClaim{Wait: run.LeaseExpiresAt.Sub(now) + time.Second}, nil
		}
		if run.AvailableAt.After(now) {
			return crawlClaim{Wait: run.AvailableAt.Sub(now)}, nil
		}
		state, rules := run.State.V, run.Rules.V
		if _, err := rules.Validate(); err != nil {
			return crawlClaim{}, err
		}
		claim := crawlClaim{Run: run, Token: str.Random(40)}
		if state.NextURL != "" && run.PagesCount < rules.MaxPages && len(state.ArticleURLs) < rules.MaxArticles {
			claim.Listing, claim.URL = true, state.NextURL
		} else if state.Cursor < len(state.ArticleURLs) {
			claim.URL = state.ArticleURLs[state.Cursor]
		} else {
			completeCrawl(ctx, &run)
			return crawlClaim{Done: true}, model.Save(ctx, &run)
		}
		if run.StartedAt == nil {
			run.StartedAt = new(now)
		}
		run.Status, run.LeaseToken, run.LeaseExpiresAt = models.CrawlRunning, claim.Token, new(now.Add(time.Minute))
		run.Version++
		if err := model.Save(ctx, &run); err != nil {
			return crawlClaim{}, err
		}
		claim.Run = run
		return claim, nil
	})
}

func finishCrawlStep(ctx context.Context, claim crawlClaim, article crawler.Article, links []string, next string, fetchErr error) (bool, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (bool, error) {
		stepErr := fetchErr
		var authorityErr error
		if claim.Run.RequestedBy != nil {
			_, authorityErr = lockCrawlerUser(ctx, claim.Run.RequestedBy, "crawlers.manage")
			if authorityErr != nil && web.StatusOf(authorityErr) != 403 && !db.IsNotFound(authorityErr) {
				return false, authorityErr
			}
		}
		source, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, claim.Run.SourceID)
		if db.IsNotFound(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		run, err := model.Query[models.CrawlerRun]().LockForUpdate().Find(ctx, claim.Run.ID)
		if db.IsNotFound(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		if run.Status != models.CrawlRunning || run.LeaseToken != claim.Token {
			return !run.Active(), nil
		}
		if authorityErr != nil || run.RequestedBy == nil || !source.Enabled {
			run.Status, run.ErrorMessage = models.CrawlCanceled, lang.Text("crawlers.actor_unavailable")
			run.FinishedAt, run.LeaseToken, run.LeaseExpiresAt = new(date.Now(ctx)), "", nil
			run.Version++
			return true, model.Save(ctx, &run)
		}
		state := run.State.V
		if claim.Listing {
			run.PagesCount++
			state.SeenPages = append(state.SeenPages, claim.URL)
			for _, link := range links {
				if len(state.ArticleURLs) >= run.Rules.V.MaxArticles {
					break
				}
				if !slices.Contains(state.ArticleURLs, link) {
					state.ArticleURLs = append(state.ArticleURLs, link)
				}
			}
			state.NextURL = ""
			if stepErr == nil && next != "" && !slices.Contains(state.SeenPages, next) && run.PagesCount < run.Rules.V.MaxPages && len(state.ArticleURLs) < run.Rules.V.MaxArticles {
				state.NextURL = next
			}
			run.DiscoveredCount = len(state.ArticleURLs)
			if stepErr == nil && len(links) == 0 {
				stepErr = errors.New(lang.Text("crawlers.no_links"))
			}
		} else {
			state.Cursor++
			run.ProcessedCount++
			if stepErr == nil {
				exists, err := model.Query[models.CrawledArticle]().WhereEq("source_id", run.SourceID).WhereEq("url_hash", crawlHash(article.SourceURL)).Exists(ctx)
				if err != nil {
					return false, err
				}
				if exists {
					run.SkippedCount++
				} else {
					record := models.CrawledArticle{SourceID: run.SourceID, RunID: run.ID, SourceURL: article.SourceURL, URLHash: crawlHash(article.SourceURL), Title: article.Title, Body: article.Body, Summary: article.Summary, Version: 1}
					if err := model.Create(ctx, &record); err != nil {
						return false, err
					}
					run.SavedCount++
				}
			}
		}
		if stepErr != nil {
			run.FailedCount++
			run.ErrorMessage = stepErr.Error()
			if len(run.ErrorMessage) > 1000 {
				run.ErrorMessage = lang.Text("crawlers.fetch_failed")
			}
			run.Logs.V = append(run.Logs.V, models.CrawlLog{URL: claim.URL, Message: run.ErrorMessage})
			if len(run.Logs.V) > 100 {
				run.Logs.V = run.Logs.V[len(run.Logs.V)-100:]
			}
		}
		run.State.V = state
		run.AvailableAt = date.Now(ctx).Add(time.Duration(run.Rules.V.DelayMS) * time.Millisecond)
		run.LeaseToken, run.LeaseExpiresAt, run.Status = "", nil, models.CrawlQueued
		run.Version++
		done := state.NextURL == "" && state.Cursor >= len(state.ArticleURLs)
		if done {
			completeCrawl(ctx, &run)
		}
		return done, model.Save(ctx, &run)
	})
}

func completeCrawl(ctx context.Context, run *models.CrawlerRun) {
	run.Status = models.CrawlCompleted
	if run.FailedCount > 0 {
		run.Status = models.CrawlPartial
		if run.SavedCount+run.SkippedCount == 0 {
			run.Status = models.CrawlFailed
		}
	}
	run.FinishedAt, run.LeaseToken, run.LeaseExpiresAt = new(date.Now(ctx)), "", nil
}

func FailCrawlerRun(ctx context.Context, id int64, dispatchToken string) error {
	initial, err := model.Find[models.CrawlerRun](db.Writer(ctx), id)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := model.Query[models.CrawlerSource]().LockForUpdate().Find(ctx, initial.SourceID); err != nil {
			if db.IsNotFound(err) {
				return nil
			}
			return err
		}
		run, err := model.Query[models.CrawlerRun]().LockForUpdate().Find(ctx, id)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !run.Active() || run.DispatchToken != dispatchToken || (run.LeaseExpiresAt != nil && run.LeaseExpiresAt.After(date.Now(ctx))) {
			return nil
		}
		run.Status, run.ErrorMessage, run.FinishedAt = models.CrawlFailed, lang.Text("crawlers.queue_failed"), new(date.Now(ctx))
		run.Version++
		return model.Save(ctx, &run)
	})
}
