package passwordresets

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
	Email                string `json:"email" transform:"lowercase"`
	Token                string `json:"token"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PasswordConfirmation).Label(lang.Text("attributes.password_confirmation")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Email,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Email.Message(lang.Text("validation.email")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
		).Label(lang.Text("attributes.email")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Token, rule.Required.Message(lang.Text("validation.required")), rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.token")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Password,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Min(8).Message(lang.Text("validation.min.string")),
			hash.Password.Message(lang.Text("validation.password_bytes")),
			rule.Confirmed.Message(lang.Text("validation.confirmed")),
		).Label(lang.Text("attributes.password")).Invalid(lang.Text("validation.invalid")),
	)
}

func Show(r *web.Request) *web.Response {
	email, token := r.URL.Query().Get("email"), r.PathValue("token")
	if len(email) > 255 || len(token) > 255 {
		return web.Abort(422)
	}
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if !r.ExpectsJSON() {
		head.Merge(r, head.Head{Title: lang.Text("titles.reset_password")})
		if user == nil {
			return inertia.Render("Auth/ResetPassword", inertia.Props{"linkValid": false})
		}
		return inertia.Render("Auth/ResetPassword", inertia.Props{"linkValid": true, "email": email, "token": token})
	}
	if user == nil {
		return web.Invalid("email", lang.Text("auth.reset_invalid_retry"))
	}
	return web.JSON(map[string]any{"email": email, "token": token, "submit_url": "/reset-password"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := model.Query[models.User]().WhereEq("email", form.Email).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{lang.Text("auth.reset_invalid")}}}}
		}
		if err != nil {
			return err
		}
		_, err = auth.ResetPassword[models.User](r.WithContext(ctx), form.Email, form.Token, form.Password)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	message := lang.Text("mailsettings.password_reset")
	if models.EmailVerificationRequired(r) {
		message = lang.Text("auth.password_reset")
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": message})
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login").With("status", message)
}
