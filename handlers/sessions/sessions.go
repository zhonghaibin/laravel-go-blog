package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Email.Message(lang.Text("validation.email")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
		).Label(lang.Text("attributes.email")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Password, rule.Required.Message(lang.Text("validation.required")), hash.Password.Message(lang.Text("validation.password_bytes"))).Label(lang.Text("attributes.password")).Invalid(lang.Text("validation.invalid")),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Text("titles.login")})
	return inertia.Render("Auth/Login")
}

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := actions.ValidateLogin(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", lang.Text("auth.invalid_credentials"))
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"user": models.CurrentUser(r)})
	}

	return auth.RedirectIntended("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}

	inertia.ClearHistory(r)
	return web.RedirectRoute("home").With("status", lang.Text("auth.logged_out"))
}
