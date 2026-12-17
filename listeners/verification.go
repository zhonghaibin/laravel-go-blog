package listeners

import (
	"app/events"
	"app/models"
	"app/services"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

func SendRegistrationVerification(ctx context.Context, e events.UserRegistered) error {
	return sendVerification(ctx, e.UserID, e.Email, e.VerificationURL)
}

func SendChangedEmailVerification(ctx context.Context, e events.UserEmailChanged) error {
	return sendVerification(ctx, e.UserID, e.Email, e.VerificationURL)
}

func sendVerification(ctx context.Context, id int64, email, link string) error {
	settings, err := services.From(ctx).LoadMailSettings(ctx)
	if err != nil {
		return err
	}
	if !settings.Available() {
		return nil
	}
	user, err := model.Find[models.User](ctx, id)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.Email != email || user.HasVerifiedEmail() {
		return nil
	}
	return mail.Use("site").To(&user).Queue(ctx, auth.VerificationEmail{URL: link})
}
