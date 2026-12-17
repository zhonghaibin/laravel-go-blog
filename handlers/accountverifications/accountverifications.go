package accountverifications

import (
	"app/lang"
	"app/models"
	"app/services"
	"app/support/accountmail"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return web.JSON(map[string]any{
		"email": user.Email, "verified": user.HasVerifiedEmail(),
		"verification_required": models.EmailVerificationRequired(r),
		"mail_available":        services.From(r).Mail.Available(),
		"resend_url":            "/account/email/verification-notification",
	})
}

func Store(r *web.Request) *web.Response {
	if !services.From(r).Mail.Available() && !models.CurrentUser(r).HasVerifiedEmail() {
		return web.Fail(web.Errorf(503, "%s", lang.Text("mailsettings.unavailable")))
	}
	message := lang.Text("mailsettings.verification_queued")
	err := db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		user, err := model.Query[models.User]().SharedLock().Find(ctx, models.CurrentUser(r).ID)
		if err != nil {
			return err
		}
		if user.HasVerifiedEmail() {
			message = lang.Text("mailsettings.already_verified")
			return nil
		}
		if err := accountmail.VerificationRate(ctx, user.Email); err != nil {
			return err
		}
		return accountmail.SendVerification(r.WithContext(ctx), &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": message})
	}
	return web.Redirect("/account").With("status", message)
}
