package galleries

import (
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
)

type Filters struct {
	Search string `json:"search"`
	Page   string `json:"page"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	failed, err := validation.Validate(r, &filters,
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Page, rule.Regex(`^[1-9][0-9]{0,5}$`).Message(lang.Text("validation.regex"))).Label(lang.Text("attributes.page")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	query := model.Query[models.Album]().WhereEq("status", models.AlbumPublished)
	if filters.Search != "" {
		query = query.WhereLike("title", "%"+filters.Search+"%", false)
	}
	page, err := query.OrderBy("sort_order").OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(12))
	if err != nil {
		return web.Fail(err)
	}
	if err := models.LoadAlbumSummaries(r, page.Items(), false); err != nil {
		return web.Fail(err)
	}
	return render(r, "Albums/Index", lang.Text("titles.albums"), "/albums", inertia.Props{"albums": page.Appends(url.Values{"search": {filters.Search}}), "filters": filters})
}

func Show(r *web.Request) *web.Response {
	album, err := model.Query[models.Album]().WhereEq("status", models.AlbumPublished).FromRoute(r.WithContext(db.Writer(r)), "album")
	if err != nil {
		return web.Fail(err)
	}
	page, err := model.Query[models.Photo]().WhereEq("album_id", album.ID).WhereEq("is_visible", true).OrderBy("sort_order").OrderBy("id").Paginate(r.WithContext(db.Writer(r)), r.Page(24))
	if err != nil {
		return web.Fail(err)
	}
	return render(r, "Albums/Show", album.Title, album.Path(), inertia.Props{"album": album.ForDisplay(), "photos": page.Map(func(photo models.Photo) map[string]any {
		return map[string]any{"id": photo.ID, "title": photo.Title, "alt_text": photo.AltText, "caption": photo.Caption, "width": photo.Width, "height": photo.Height, "url": photo.ForDisplay().URL}
	})})
}

func render(r *web.Request, component, title, path string, props inertia.Props) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(props).WithHeader("Cache-Control", "no-store")
	}
	navigation, err := models.PublicNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	props["navigation"] = navigation
	head.Merge(r, head.Head{Title: title, Canonical: head.CanonicalURL(services.From(r).SEO.URL(path))})
	return inertia.Render(component, props).WithHeader("Cache-Control", "no-store")
}
