package accountmail

import (
	"context"
	"crypto/sha256"
	"fmt"

	"app/lang"
	"app/models"
	"app/services"
	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

func VerificationRate(ctx context.Context, email string) error {
	key := fmt.Sprintf("site:verification:%x", sha256.Sum256([]byte(email)))
	_, err := rate.Attempt(ctx, key, rate.PerMinute(1), rate.PerDay(10))
	return err
}

func SendVerification(r *web.Request, user *models.User) error {
	settings, err := services.From(r).LoadMailSettings(r)
	if err != nil {
		return err
	}
	if !settings.Available() {
		return web.Errorf(503, "%s", lang.Text("mailsettings.unavailable"))
	}
	return auth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *models.User, link string) error {
		return mail.Use("site").To(user).Queue(ctx, auth.VerificationEmail{URL: link})
	})
}
