package crawledarticles

import (
	"net/url"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/crawlers"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Input struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Summary string `json:"summary"`
	Version int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message(lang.Text("validation.required")), rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body, rule.Required.Message(lang.Text("validation.required")), rule.Max(200000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Summary, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.summary")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[crawlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	source, err := model.FromRoute[models.CrawlerSource](r.WithContext(db.Writer(r)), "source")
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.CrawledArticle]().WhereEq("source_id", source.ID)
	if filters.Search != "" {
		query = query.WhereLike("title", "%"+filters.Search+"%", false)
	}
	if filters.Status == "pending" {
		query = query.WhereNull("imported_at")
	} else if filters.Status == "imported" {
		query = query.WhereNotNull("imported_at")
	}
	page, err := query.OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	articles := page.Map(func(article models.CrawledArticle) models.CrawledArticle { article.Body = ""; return article })
	return crawlers.Render(r, "Admin/CrawledArticles", lang.Text("crawlers.results"), inertia.Props{"source": source, "articles": articles.Appends(url.Values{"search": {filters.Search}, "status": {filters.Status}}), "filters": filters})
}

func Show(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.CrawlerSource](r.WithContext(db.Writer(r)), "source")
	if err != nil {
		return web.Fail(err)
	}
	article, err := model.Query[models.CrawledArticle]().WhereEq("source_id", source.ID).FromRoute(r.WithContext(db.Writer(r)), "article")
	if err != nil {
		return web.Fail(err)
	}
	categories, err := model.Query[models.Category]().OrderBy("sort_order").OrderBy("id").Get(r.WithContext(db.Writer(r)))
	if err != nil {
		return web.Fail(err)
	}
	return crawlers.Render(r, "Admin/CrawledArticle", article.Title, inertia.Props{"source": source, "article": article, "categories": categories})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("article")
	if err != nil {
		return web.Fail(err)
	}
	article, err := actions.SaveCrawledArticle(r, sourceID, id, actions.CrawledInput(form))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(article)
	}
	return web.Redirect(articlePath(sourceID, id)).With("status", lang.Text("crawlers.article_saved"))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[crawlers.VersionInput]()
	if err != nil {
		return web.Fail(err)
	}
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("article")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteCrawledArticle(r, sourceID, id, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/admin/crawlers/"+strconv.FormatInt(sourceID, 10)+"/articles").With("status", lang.Text("crawlers.article_deleted"))
}

func articlePath(sourceID, id int64) string {
	return "/admin/crawlers/" + strconv.FormatInt(sourceID, 10) + "/articles/" + strconv.FormatInt(id, 10)
}
