package adminsessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/sessions"
	"app/lang"
	"app/models"
	"app/services"
)

func Create(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil && models.CanAccessAdmin(r, user) && models.EmailAllowed(r, user) {
		return web.Redirect(models.AdminHome(r, models.CurrentUser(r)))
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.admin_login"), Robots: "noindex, nofollow"})
	return inertia.Render("Admin/Login").WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[sessions.Login]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := actions.ValidateLogin(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", lang.Text("auth.invalid_admin_credentials"))
	}
	access, err := services.From(r).LoadAdminAccess(r, user)
	if err != nil {
		return web.Fail(err)
	}
	ctx := models.WithAdminAccess(r, access)
	if !models.CanAccessAdmin(ctx, user) {
		return web.Invalid("email", lang.Text("auth.invalid_admin_credentials"))
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect(models.AdminHome(ctx, user))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/admin/login").With("status", lang.Text("auth.admin_logged_out"))
}
