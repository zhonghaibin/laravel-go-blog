package crawlers

import (
	"net/url"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
	"app/support/crawler"
)

type Input struct {
	Name            string `json:"name"`
	StartURL        string `json:"start_url"`
	Mode            string `json:"mode"`
	LinkSelector    string `json:"link_selector"`
	NextSelector    string `json:"next_selector"`
	TitleSelector   string `json:"title_selector"`
	BodySelector    string `json:"body_selector"`
	SummarySelector string `json:"summary_selector"`
	RemoveSelector  string `json:"remove_selector"`
	MaxPages        int    `json:"max_pages"`
	MaxArticles     int    `json:"max_articles"`
	DelayMS         int    `json:"delay_ms"`
	Enabled         bool   `json:"enabled"`
	Version         int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message(lang.Text("validation.required")), rule.Max(120).Message(lang.Text("validation.max.string"))).Label(lang.Text("crawlers.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.StartURL, rule.Required.Message(lang.Text("validation.required")), rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("crawlers.start_url")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Mode, rule.Required.Message(lang.Text("validation.required")), rule.In("list", "article").Message(lang.Text("validation.in"))).Label(lang.Text("crawlers.mode")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.LinkSelector, rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.link_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.NextSelector, rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.next_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.TitleSelector, rule.Required.Message(lang.Text("validation.required")), rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.title_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.BodySelector, rule.Required.Message(lang.Text("validation.required")), rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.body_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SummarySelector, rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.summary_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.RemoveSelector, rule.Max(500).Message(lang.Text("crawlers.selector_invalid"))).Label(lang.Text("crawlers.remove_selector")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.MaxPages, rule.Min(1).Message(lang.Text("crawlers.limits_invalid")), rule.Max(10).Message(lang.Text("crawlers.limits_invalid"))).Label(lang.Text("crawlers.max_pages")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.MaxArticles, rule.Min(1).Message(lang.Text("crawlers.limits_invalid")), rule.Max(50).Message(lang.Text("crawlers.limits_invalid"))).Label(lang.Text("crawlers.max_articles")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.DelayMS, rule.Min(500).Message(lang.Text("crawlers.limits_invalid")), rule.Max(10000).Message(lang.Text("crawlers.limits_invalid"))).Label(lang.Text("crawlers.delay_ms")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Enabled).Label(lang.Text("attributes.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func (f Input) Config() crawler.Rules {
	return crawler.Rules{StartURL: f.StartURL, Mode: f.Mode, LinkSelector: f.LinkSelector, NextSelector: f.NextSelector, TitleSelector: f.TitleSelector, BodySelector: f.BodySelector, SummarySelector: f.SummarySelector, RemoveSelector: f.RemoveSelector, MaxPages: f.MaxPages, MaxArticles: f.MaxArticles, DelayMS: f.DelayMS}
}

type VersionInput struct {
	Version int64 `json:"version"`
}

func (f *VersionInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")))
}

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   string `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In("pending", "imported").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Page, rule.Regex("^[1-9][0-9]{0,5}$").Message(lang.Text("validation.regex"))).Label(lang.Text("attributes.page")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.CrawlerSource]()
	if filters.Search != "" {
		query = query.WhereLike("name", "%"+filters.Search+"%", false)
	}
	sources, err := query.OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return Render(r, "Admin/Crawlers", lang.Text("crawlers.title"), inertia.Props{"sources": sources.Appends(url.Values{"search": {filters.Search}}), "filters": filters})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("crawlers.manage")); err != nil {
		return web.Fail(err)
	}
	return Render(r, "Admin/CrawlerEditor", lang.Text("crawlers.create"), inertia.Props{"source": nil, "runs": nil})
}

func Show(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.CrawlerSource](r.WithContext(db.Writer(r)), "source")
	if err != nil {
		return web.Fail(err)
	}
	runs, err := model.Query[models.CrawlerRun]().WhereEq("source_id", source.ID).OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	return Render(r, "Admin/CrawlerEditor", source.Name, inertia.Props{"source": source, "runs": runs})
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	if id < 1 {
		return web.Abort(404)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	source, err := actions.SaveCrawler(r, id, actions.CrawlerInput{Name: form.Name, Rules: form.Config(), Enabled: form.Enabled, Version: form.Version})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		if id == 0 {
			return web.Created(source)
		}
		return web.JSON(source)
	}
	return web.Redirect("/admin/crawlers/"+strconv.FormatInt(source.ID, 10)).With("status", lang.Text("crawlers.saved"))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[VersionInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteCrawler(r, id, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/admin/crawlers").With("status", lang.Text("crawlers.deleted"))
}

func Render(r *web.Request, component, title string, props inertia.Props) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: title})
	return inertia.Render(component, props)
}
