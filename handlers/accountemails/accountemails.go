package accountemails

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
	"go.laravel.com/event"
)

type Input struct {
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
	Version         int64  `json:"version"`
}

func (f *Input) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Email.Message(lang.Text("validation.email")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
			model.Unique[models.User]().Message(lang.Text("validation.unique")).Ignore(models.CurrentUser(r)),
		).Label(lang.Text("attributes.email")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	changed := false
	verificationRequired := models.EmailVerificationRequired(r)
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return err
		}
		verificationRequired = settings.RequireEmailVerification
		ctx = models.WithEmailVerification(ctx, verificationRequired)
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, models.CurrentUser(r).ID)
		if err != nil {
			return err
		}
		if !models.EmailAllowed(ctx, &user) {
			return web.Errorf(403, "%s", lang.Text("auth.verify_current_email"))
		}
		if !hash.Check(form.CurrentPassword, user.Password) {
			return web.Errorf(403, "%s", lang.Text("auth.password_changed"))
		}
		if user.ProfileVersion != form.Version {
			return web.Errorf(409, "%s", lang.Text("account.stale"))
		}
		changed = user.Email != form.Email
		if !changed {
			return nil
		}
		if err := model.Update(ctx, &user, db.Values{
			"email": form.Email, "email_verified_at": nil, "remember_token": nil,
			"profile_version": user.ProfileVersion + 1,
		}); err != nil {
			return err
		}
		user.Email, user.EmailVerifiedAt = form.Email, nil
		link, err := auth.VerificationLink(r.WithContext(ctx), &user)
		if err != nil {
			return err
		}
		return event.Dispatch(ctx, events.UserEmailChanged{UserID: user.ID, Email: user.Email, VerificationURL: link})
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", lang.Text("auth.email_taken"))
	}
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !changed {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"message": lang.Text("auth.email_unchanged"), "verification_required": false})
		}
		return web.Redirect("/account").With("status", lang.Text("auth.email_unchanged"))
	}
	r.Session().DestroyOtherSessions(models.CurrentUser(r).AuthIdentifier())
	if err := auth.Logout(r); err != nil {
		return adminaccess.Failure(r, err)
	}
	inertia.ClearHistory(r)
	message := lang.Text("mailsettings.changed")
	target := "login"
	if verificationRequired {
		message = lang.Text("mailsettings.changed_required")
		target = "verification.notice"
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": message, "verification_required": verificationRequired})
	}
	return web.RedirectRoute(target).With("status", message)
}
