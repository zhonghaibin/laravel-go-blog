package navigationtargets

import (
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Filters struct {
	Kind   string `json:"kind"`
	Search string `json:"search"`
	Page   string `json:"page"`
}

type Target struct {
	ID        int64  `json:"id"`
	Label     string `json:"label"`
	Slug      string `json:"slug,omitzero"`
	Status    string `json:"status,omitzero"`
	IsVisible *bool  `json:"is_visible,omitzero"`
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
		rule.Field(&filters.Kind, rule.Required.Message(lang.Text("validation.required")), rule.In("static", "category", "page").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.kind")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Page, rule.Regex(`^[1-9][0-9]{0,5}$`).Message(lang.Text("validation.regex"))).Label(lang.Text("attributes.page")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	if filters.Kind == "static" {
		return web.JSON(map[string]any{"data": models.StaticNavigationOptions()})
	}
	query := db.Table("categories").Select("id", "is_visible").SelectRaw("name AS label")
	searchColumn := "name"
	if filters.Kind == "page" {
		query = db.Table("pages").Select("id", "slug", "status").SelectRaw("title AS label")
		searchColumn = "title"
	}
	if filters.Search != "" {
		query = query.WhereLike(searchColumn, "%"+filters.Search+"%", false)
	}
	options, err := query.OrderBy("id").Paginate[Target](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(options.Appends(url.Values{"kind": {filters.Kind}, "search": {filters.Search}}))
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "navigation.view"
	}
	return "navigation.manage"
}
