package registrations

import (
	"context"

	"app/events"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
)

type SignUp struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PasswordConfirmation).Label(lang.Text("attributes.password_confirmation")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Name,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Email,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Email.Message(lang.Text("validation.email")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
			model.Unique[models.User]().Message(lang.Text("validation.unique")),
		).Label(lang.Text("attributes.email")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Password,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Min(8).Message(lang.Text("validation.min.string")),
			hash.Password.Message(lang.Text("validation.password_bytes")),
			rule.Confirmed.Message(lang.Text("validation.confirmed")),
		).Label(lang.Text("attributes.password")).Invalid(lang.Text("validation.invalid")),
	)
}

func Create(r *web.Request) *web.Response {
	if !services.From(r).Site.RegistrationOpen {
		return web.Abort(403)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.register")})
	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	if !services.From(r).Site.RegistrationOpen {
		return web.Abort(403)
	}
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: password}
	if err := db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return err
		}
		if !settings.RegistrationOpen {
			return web.Errorf(403, "%s", lang.Text("auth.registration_closed"))
		}
		fresh := models.User{Name: form.Name, Email: form.Email, Password: password}
		if err := model.Create(ctx, &fresh); err != nil {
			return err
		}
		user = fresh
		link, err := auth.VerificationLink(r.WithContext(ctx), &fresh)
		if err != nil {
			return err
		}
		return event.Dispatch(ctx, events.UserRegistered{UserID: fresh.ID, Email: fresh.Email, VerificationURL: link})
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", lang.Text("auth.email_registered"))
		}

		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.Created(user)
	}

	message := lang.Text("mailsettings.registered")
	if !services.From(r).Mail.Available() {
		message = lang.Text("mailsettings.registered_unavailable")
	} else if services.From(r).Site.RequireEmailVerification {
		message = lang.Text("mailsettings.registered_required")
	}
	return web.RedirectRoute("login").With("status", message)
}
