package crawlerruns

import (
	"context"
	"errors"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/crawlers"
	"app/jobs"
	"app/lang"
	"app/models"
	"app/services"
	"app/support/adminaccess"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[crawlers.VersionInput]()
	if err != nil {
		return web.Fail(err)
	}
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	if !services.From(r).CrawlerQueueReady {
		return web.Invalid("source", lang.Text("crawlers.queue_required"))
	}
	run, err := actions.StartCrawler(r, sourceID, form.Version)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := enqueue(r, run); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.Created(run)
	}
	return web.Redirect(runPath(sourceID, run.ID)).With("status", lang.Text("crawlers.started"))
}

func Show(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.CrawlerSource](r.WithContext(db.Writer(r)), "source")
	if err != nil {
		return web.Fail(err)
	}
	run, err := model.Query[models.CrawlerRun]().WhereEq("source_id", source.ID).FromRoute(r.WithContext(db.Writer(r)), "run")
	if err != nil {
		return web.Fail(err)
	}
	return crawlers.Render(r, "Admin/CrawlerRun", source.Name, inertia.Props{"source": source, "run": run, "recoverable": (run.State.V.NextURL != "" || run.State.V.Cursor < len(run.State.V.ArticleURLs)) && (run.Status != models.CrawlRunning || run.LeaseExpiresAt == nil || !run.LeaseExpiresAt.After(date.Now(r)))})
}

func Update(r *web.Request) *web.Response { return change(r, true) }

func Destroy(r *web.Request) *web.Response { return change(r, false) }

func change(r *web.Request, resume bool) *web.Response {
	form, err := r.Validate[crawlers.VersionInput]()
	if err != nil {
		return web.Fail(err)
	}
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("run")
	if err != nil {
		return web.Fail(err)
	}
	if resume && !services.From(r).CrawlerQueueReady {
		return web.Invalid("source", lang.Text("crawlers.queue_required"))
	}
	run, err := actions.ChangeCrawlerRun(r, sourceID, id, form.Version, resume)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if resume {
		if err := enqueue(r, run); err != nil {
			return web.Fail(err)
		}
	}
	if r.ExpectsJSON() {
		return web.JSON(run)
	}
	return web.Redirect(runPath(sourceID, id)).With("status", lang.Text("crawlers.run_updated"))
}

func enqueue(ctx context.Context, run models.CrawlerRun) error {
	_, err := queue.OnConnection(services.From(ctx).CrawlerQueue).Dispatch(ctx, jobs.CrawlArticles{RunID: run.ID, Token: run.DispatchToken})
	if err != nil {
		cleanupErr := actions.FailCrawlerRun(context.WithoutCancel(ctx), run.ID, run.DispatchToken)
		return errors.Join(web.Errorf(503, "%s", lang.Text("crawlers.queue_failed")), cleanupErr)
	}
	return nil
}

func runPath(sourceID, id int64) string {
	return "/admin/crawlers/" + strconv.FormatInt(sourceID, 10) + "/runs/" + strconv.FormatInt(id, 10)
}
