package navigationmenus

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

type Input struct {
	Version int64                                           `json:"version"`
	Enabled *bool                                           `json:"enabled"`
	Menus   validation.Sometimes[*[]actions.NavigationNode] `json:"menus"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled).Label(lang.Text("attributes.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Menus, rule.Max(50).Message(lang.Text("validation.max.array"))).Label(lang.Text("attributes.menus")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	state, err := actions.ReadNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"menus": state.Menus, "static_options": models.StaticNavigationOptions(), "max_depth": 2, "max_roots": 50, "max_items": 200})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.Menus.Present || form.Menus.Value == nil {
		return web.Invalid("menus", lang.Text("navigation.explicit_menus"))
	}
	menu, err := actions.SaveNavigationMenu(r, r.PathValue("menu"), form.Version, form.Enabled, *form.Menus.Value)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(menu)
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "navigation.view"
	}
	return "navigation.manage"
}
