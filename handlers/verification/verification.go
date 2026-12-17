package verification

import (
	"context"
	"crypto/sha1"
	"crypto/subtle"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
	"app/support/accountmail"
)

type Input struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Email.Message(lang.Text("validation.email")),
			rule.Max(255).Message(lang.Text("validation.max.string")),
		).Label(lang.Text("attributes.email")).Invalid(lang.Text("validation.invalid")),
	)
}

func Show(r *web.Request) *web.Response {
	if !r.ExpectsJSON() {
		head.Merge(r, head.Head{Title: lang.Text("titles.verify_email")})
		return inertia.Render("Auth/VerifyEmail")
	}
	return web.JSON(map[string]any{
		"message":               lang.Text("mailsettings.verification_instructions"),
		"resend_url":            "/email/verification-notification",
		"login_url":             "/login",
		"mail_available":        services.From(r).Mail.Available(),
		"verification_required": models.EmailVerificationRequired(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !services.From(r).Mail.Available() {
		return web.Fail(web.Errorf(503, "%s", lang.Text("mailsettings.unavailable")))
	}
	if err := accountmail.VerificationRate(r, form.Email); err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("email", form.Email).WhereNull("email_verified_at").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		if err := accountmail.SendVerification(r, &user); err != nil {
			return web.Fail(err)
		}
	}
	message := lang.Text("auth.verification_sent")
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": message})
	}
	return web.RedirectRoute("verification.notice").With("status", message)
}

func Update(r *web.Request) *web.Response {
	if err := urls.Verify(r, r.URL); err != nil {
		if errors.Is(err, urls.ErrExpired) || errors.Is(err, urls.ErrInvalidSignature) {
			return web.Fail(web.Errorf(403, "%s", lang.Text("auth.verification_invalid")))
		}
		return web.Fail(err)
	}
	verifiedID := int64(0)
	err := db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		user, err := model.Query[models.User]().LockForUpdate().FromRoute(r.WithContext(ctx), "id")
		if err != nil {
			return err
		}
		// The framework signs this hash into the link; a changed email invalidates old links.
		expected := fmt.Sprintf("%x", sha1.Sum([]byte(user.EmailForVerification())))
		if subtle.ConstantTimeCompare([]byte(r.PathValue("hash")), []byte(expected)) != 1 {
			return auth.ErrInvalidVerificationLink
		}
		verifiedID = user.ID
		if user.HasVerifiedEmail() {
			return nil
		}
		return model.Update(ctx, &user, db.Values{"email_verified_at": date.Now(ctx)})
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": lang.Text("mailsettings.verified"), "verified": true})
	}
	if current := models.CurrentUser(r); current != nil && current.ID == verifiedID {
		return web.Redirect("/account").With("status", lang.Text("mailsettings.verified"))
	}
	return web.RedirectRoute("login").With("status", lang.Text("auth.verified_redirect"))
}
