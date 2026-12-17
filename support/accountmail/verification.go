package accountmail

import (
	"app/lang"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

type RequireVerification struct{}

func (RequireVerification) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if models.EmailAllowed(r, user) {
		return next(r)
	}
	if r.ExpectsJSON() {
		return web.Fail(web.Errorf(403, "%s", lang.Text("auth.verify_email")))
	}
	return (auth.RequireVerifiedEmail{}).Handle(r, next)
}
