package passwords

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Input struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PasswordConfirmation).Label(lang.Text("attributes.password_confirmation")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Password,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Min(8).Message(lang.Text("validation.min.string")),
			hash.Password.Message(lang.Text("validation.password_bytes")),
			rule.Confirmed.Message(lang.Text("validation.confirmed")),
		).Label(lang.Text("attributes.password")).Invalid(lang.Text("validation.invalid")),
	)
}
func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Text("titles.account_security")})
	return inertia.Render("Admin/Account")
}
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return err
		}
		ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, models.CurrentUser(r).ID)
		if err != nil {
			return err
		}
		if !models.EmailAllowed(ctx, &user) || !hash.Check(form.CurrentPassword, user.Password) {
			return web.Errorf(403, "%s", lang.Text("auth.session_changed"))
		}
		return auth.UpdatePassword(r.WithContext(ctx), form.Password)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	if r.URL.Path == "/account/password" && r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": lang.Text("auth.password_updated")})
	}
	if r.URL.Path == "/account/password" {
		return web.Redirect("/account").With("status", lang.Text("auth.password_updated"))
	}
	return web.Redirect("/admin/account").With("status", lang.Text("auth.password_updated"))
}
