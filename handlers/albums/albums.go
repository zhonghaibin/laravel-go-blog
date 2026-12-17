package albums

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
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   string `json:"page"`
}

type Input struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	SortOrder   int    `json:"sort_order"`
	Version     int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message(lang.Text("validation.required")), rule.Max(120).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Description, rule.Max(1000).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.Required.Message(lang.Text("validation.required")), rule.In(models.AlbumDraft, models.AlbumPublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

type DeleteInput struct {
	Version int64 `json:"version"`
}

func (f *DeleteInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("albums.view")); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	failed, err := validation.Validate(r, &filters,
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Status, rule.In(models.AlbumDraft, models.AlbumPublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Page, rule.Regex(`^[1-9][0-9]{0,5}$`).Message(lang.Text("validation.regex"))).Label(lang.Text("attributes.page")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	query := model.Query[models.Album]()
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Search != "" {
		query = query.WhereLike("title", "%"+filters.Search+"%", false)
	}
	page, err := query.OrderBy("sort_order").OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	items := page.Items()
	if err := models.LoadAlbumSummaries(r, items, true); err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"albums": page.Appends(url.Values{"search": {filters.Search}, "status": {filters.Status}}), "filters": filters}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.albums")})
	return inertia.Render("Admin/Albums", props)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("albums.manage")); err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.albums")})
	return inertia.Render("Admin/AlbumEditor", inertia.Props{"album": nil, "photos": nil})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("albums.view")); err != nil {
		return web.Fail(err)
	}
	album, err := model.FromRoute[models.Album](r.WithContext(db.Writer(r)), "album")
	if err != nil {
		return web.Fail(err)
	}
	page, err := model.Query[models.Photo]().WhereEq("album_id", album.ID).OrderBy("sort_order").OrderBy("id").Paginate(r.WithContext(db.Writer(r)), r.Page(24))
	if err != nil {
		return web.Fail(err)
	}
	photos := page.Map(func(photo models.Photo) models.Photo {
		return photo.ForAdministration()
	})
	props := inertia.Props{"album": album.ForDisplay(), "photos": photos}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: album.Title})
	return inertia.Render("Admin/AlbumEditor", props)
}

func Store(r *web.Request) *web.Response { return save(r, 0) }
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("album")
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
	album, err := actions.SaveAlbum(r, id, actions.AlbumInput(form))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		if id == 0 {
			return web.Created(album)
		}
		return web.JSON(album)
	}
	return web.Redirect("/admin/albums/"+strconv.FormatInt(album.ID, 10)).With("status", lang.Text("albums.saved"))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("album")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteAlbum(r, id, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/admin/albums").With("status", lang.Text("albums.deleted"))
}
