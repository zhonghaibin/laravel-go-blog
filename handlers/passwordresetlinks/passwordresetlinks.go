package passwordresetlinks

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/verification"
	"app/lang"
	"app/models"
	"app/services"
)

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Text("titles.forgot_password")})
	return inertia.Render("Auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[verification.Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !services.From(r).Mail.Available() {
		return web.Fail(web.Errorf(503, "%s", lang.Text("mailsettings.unavailable")))
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	message := lang.Text("auth.reset_sent")
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": message})
	}
	return web.Redirect("/forgot-password").With("status", message)
}
