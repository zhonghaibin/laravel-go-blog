package navigation

import (
	"go.laravel.com/auth"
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
	All bool `json:"all"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.All).Label(lang.Text("attributes.all")).Invalid(lang.Text("validation.invalid")),
	)
}

type Input actions.NavigationInput

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled).Label(lang.Text("attributes.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.OpenInNewTab).Label(lang.Text("attributes.open_in_new_tab")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Label,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(50).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.label")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Kind, rule.Required.Message(lang.Text("validation.required")), rule.In("link", "category", "page", "static").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.kind")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.URL, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.url")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.PageID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.page_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.StaticKey, rule.Max(30).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.static_key")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ParentID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.parent_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ChildrenMode, rule.In("manual", "none", "categories").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.children_mode")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Position, rule.Required.Message(lang.Text("validation.required")), rule.In("header", "footer").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.position")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
	)
}

type UpdateInput Input

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled).Label(lang.Text("attributes.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.OpenInNewTab).Label(lang.Text("attributes.open_in_new_tab")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Label,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(50).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.label")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Kind, rule.Required.Message(lang.Text("validation.required")), rule.In("link", "category", "page", "static").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.kind")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.URL, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.url")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.PageID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.page_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.StaticKey, rule.Max(30).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.static_key")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ParentID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.parent_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ChildrenMode, rule.In("manual", "none", "categories").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.children_mode")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Position, rule.Required.Message(lang.Text("validation.required")), rule.In("header", "footer").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.position")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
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
	filters, err := r.Query[Filters]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !filters.All && !adminaccess.IsRequest(r) {
		items, err := models.PublicNavigation(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"data": items}).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, follow")
	}
	if err := authorize(r); err != nil {
		return web.Fail(err)
	}
	state, err := actions.ReadNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	if adminaccess.IsRequest(r) && !r.ExpectsJSON() {
		categories, err := model.Query[models.Category]().OrderBy("sort_order").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		head.Merge(r, head.Head{Title: lang.Text("titles.navigation")})
		return inertia.Render("Admin/Navigation", inertia.Props{"items": state.Items, "categories": categories, "menus": state.Menus, "staticOptions": models.StaticNavigationOptions()})
	}
	return web.JSON(map[string]any{"data": state.Items, "menus": state.Menus}).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, nofollow")
}

func Show(r *web.Request) *web.Response {
	if err := authorize(r); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("navigation")
	if err != nil {
		return web.Fail(err)
	}
	state, err := actions.ReadNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, item := range state.Items {
		if item.ID == id {
			return web.JSON(item)
		}
	}
	return web.Abort(404)
}

func Store(r *web.Request) *web.Response {
	if err := authorize(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := actions.CreateNavigationItem(r, actions.NavigationInput(form))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/navigation").With("status", lang.Text("navigation.created"))
	}
	return web.Created(item)
}

func Update(r *web.Request) *web.Response {
	if err := authorize(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("navigation")
	if err != nil {
		return web.Fail(err)
	}
	item, err := actions.UpdateNavigationItem(r, id, actions.NavigationInput(form))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/navigation").With("status", lang.Text("navigation.updated"))
	}
	return web.JSON(item)
}

func Destroy(r *web.Request) *web.Response {
	if err := authorize(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("navigation")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteNavigationItem(r, id, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/navigation").With("status", lang.Text("navigation.deleted"))
	}
	return web.NoContent()
}

func authorize(r *web.Request) error {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return err
	}
	if !models.EmailAllowed(r, models.CurrentUser(r)) {
		return web.Errorf(403, "%s", lang.Text("auth.verify_email"))
	}
	return nil
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "navigation.view"
	}
	return "navigation.manage"
}
