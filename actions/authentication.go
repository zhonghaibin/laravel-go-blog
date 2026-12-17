package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

func ValidateLogin(r *web.Request, email, password string) (*models.User, error) {
	return db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (*models.User, error) {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return nil, err
		}
		_, err = model.Query[models.User]().WhereEq("email", email).LockForUpdate().First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		// Password rehashing during validation must not overwrite a concurrent password reset.
		user, err := auth.Validate[models.User](r.WithContext(ctx), email, password)
		if err != nil || user == nil {
			return user, err
		}
		if settings.RequireEmailVerification && !user.HasVerifiedEmail() {
			return nil, &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{lang.Text("auth.verify_before_login")}}}}
		}
		return user, nil
	})
}
