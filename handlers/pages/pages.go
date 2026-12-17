package pages

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"strconv"

	"app/lang"
	"app/models"
	"app/support/adminaccess"
	"app/support/richtext"
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   string `json:"page"`
}

type Input struct {
	Title          string                        `json:"title"`
	Slug           string                        `json:"slug"`
	Body           string                        `json:"body"`
	BodyFormat     *string                       `json:"body_format"`
	Status         *string                       `json:"status"`
	Summary        validation.Sometimes[*string] `json:"summary"`
	SEOTitle       validation.Sometimes[*string] `json:"seo_title"`
	SEODescription validation.Sometimes[*string] `json:"seo_description"`
	SEONoindex     *bool                         `json:"seo_noindex"`
	Version        int64                         `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SEONoindex).Label(lang.Text("attributes.seo_noindex")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Title,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Slug,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(100).Message(lang.Text("validation.max.string")),
			rule.Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).Message(lang.Text("validation.regex")),
		).Label(lang.Text("attributes.slug")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(200000).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.BodyFormat, rule.In("plain", "html").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.body_format")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In(models.PageDraft, models.PagePublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Summary, rule.Max(300).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.summary")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEOTitle, rule.Max(70).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.seo_title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEODescription, rule.Max(200).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.seo_description")).Invalid(lang.Text("validation.invalid")),
	)
}

type UpdateInput Input

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SEONoindex).Label(lang.Text("attributes.seo_noindex")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Title,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Slug,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(100).Message(lang.Text("validation.max.string")),
			rule.Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).Message(lang.Text("validation.regex")),
		).Label(lang.Text("attributes.slug")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(200000).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.BodyFormat, rule.In("plain", "html").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.body_format")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In(models.PageDraft, models.PagePublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Summary, rule.Max(300).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.summary")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEOTitle, rule.Max(70).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.seo_title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEODescription, rule.Max(200).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.seo_description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

type DeleteInput struct {
	Version int64 `json:"version"`
}

func (f *DeleteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	failed, err := validation.Validate(r,
		&filters,
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Status, rule.In(models.PageDraft, models.PagePublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Page, rule.Regex(`^[1-9][0-9]{0,5}$`).Message(lang.Text("validation.regex"))).Label(lang.Text("attributes.page")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	query := model.Query[models.Page]()
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Page]) *model.Builder[models.Page] {
			return q.WhereLike("title", "%"+filters.Search+"%", false).OrWhereLike("slug", "%"+filters.Search+"%", false)
		})
	}
	pages, err := query.Select("id", "title", "slug", "summary", "status", "seo_noindex", "published_at", "version", "created_at", "updated_at").
		OrderByDesc("updated_at").OrderByDesc("id").Paginate[models.Page](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	result := pages.Appends(url.Values{"search": {filters.Search}, "status": {filters.Status}}).Map(func(page models.Page) map[string]any {
		return map[string]any{"id": page.ID, "title": page.Title, "slug": page.Slug, "summary": page.Summary,
			"status": page.Status, "seo_noindex": page.SEONoindex, "published_at": page.PublishedAt,
			"version": page.Version, "created_at": page.CreatedAt, "updated_at": page.UpdatedAt, "url": page.Path()}
	})
	props := inertia.Props{"pages": result, "filters": filters}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.pages")})
	return inertia.Render("Admin/Pages", props)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("pages.manage")); err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.pages")})
	return inertia.Render("Admin/PageEditor", inertia.Props{"page": nil, "content_html": "<p></p>"})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	page = page.ForReading()
	document := richtext.Render(page.Body, page.BodyFormat)
	props := inertia.Props{"page": page, "content_html": document.HTML, "headings": document.Headings}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: page.Title})
	return inertia.Render("Admin/PageEditor", props)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	page := models.Page{UserID: new(models.CurrentUser(r).ID), BodyFormat: "html", Status: models.PageDraft, Version: 1}
	if err := fill(r, &page, form); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &page); err != nil {
		return writeFailure(r, err)
	}
	if r.ExpectsJSON() {
		return web.Created(page.ForReading())
	}
	return web.Redirect("/admin/pages/"+strconv.FormatInt(page.ID, 10)).With("status", lang.Text("pages.saved"))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (models.Page, error) {
		page, err := model.Query[models.Page]().LockForUpdate().FromRoute(r.WithContext(ctx), "page")
		if err != nil {
			return models.Page{}, err
		}
		if page.Version != form.Version {
			return models.Page{}, web.Errorf(http.StatusConflict, "%s", lang.Text("pages.stale"))
		}
		if page.PublishedAt != nil && page.Slug != form.Slug {
			return models.Page{}, &web.InputError{Fields: validation.Errors{{Field: "slug", Messages: []string{lang.Text("pages.slug_published")}}}}
		}
		if err := fill(ctx, &page, Input(form)); err != nil {
			return models.Page{}, err
		}
		page.Version++
		if err := model.Save(ctx, &page); err != nil {
			return models.Page{}, err
		}
		return page, nil
	})
	if err != nil {
		return writeFailure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(page.ForReading())
	}
	return web.Redirect("/admin/pages/"+strconv.FormatInt(page.ID, 10)).With("status", lang.Text("pages.saved"))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		page, err := model.Query[models.Page]().LockForUpdate().FromRoute(r.WithContext(ctx), "page")
		if err != nil {
			return err
		}
		if page.Version != form.Version {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("pages.stale_delete"))
		}
		used, err := model.Query[models.NavigationItem]().WhereEq("page_id", page.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("pages.in_navigation"))
		}
		return model.Delete(ctx, &page)
	})
	if err != nil {
		return writeFailure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/admin/pages").With("status", lang.Text("pages.deleted"))
}

func fill(ctx context.Context, page *models.Page, form Input) error {
	if form.BodyFormat != nil {
		page.BodyFormat = *form.BodyFormat
	}
	body := form.Body
	if page.BodyFormat == "html" {
		body = richtext.Sanitize(body)
	}
	document := richtext.Render(body, page.BodyFormat)
	if document.Text == "" || utf8.RuneCountInString(document.Text) > 60000 {
		return &web.InputError{Fields: validation.Errors{{Field: "body", Messages: []string{lang.Text("pages.body_invalid")}}}}
	}
	page.Title, page.Slug, page.Body = strings.TrimSpace(form.Title), form.Slug, body
	for _, field := range []struct {
		input  validation.Sometimes[*string]
		target *string
	}{
		{form.Summary, &page.Summary}, {form.SEOTitle, &page.SEOTitle}, {form.SEODescription, &page.SEODescription},
	} {
		if field.input.Present {
			*field.target = ""
			if field.input.Value != nil {
				*field.target = strings.TrimSpace(*field.input.Value)
			}
		}
	}
	if form.SEONoindex != nil {
		page.SEONoindex = *form.SEONoindex
	}
	if form.Status != nil {
		page.Status = *form.Status
	}
	if page.Status == models.PagePublished && page.PublishedAt == nil {
		page.PublishedAt = new(date.Now(ctx))
	}
	return nil
}

func writeFailure(r *web.Request, err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("slug", lang.Text("pages.slug_taken"))
	}
	return adminaccess.Failure(r, err)
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "pages.view"
	}
	return "pages.manage"
}
