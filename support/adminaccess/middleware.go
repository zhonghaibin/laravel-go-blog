package adminaccess

import (
	"app/models"
	"app/services"
	"app/support/accountmail"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strings"
)

type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) == nil {
		if !r.ExpectsJSON() && strings.HasPrefix(r.URL.Path, "/admin") {
			return web.Redirect("/admin/login").WithHeader("Cache-Control", "private, no-store")
		}
		return web.Fail(auth.ErrUnauthenticated)
	}
	if r.Method == "POST" && r.URL.Path == "/admin/logout" {
		return next(r).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, nofollow")
	}
	if err := auth.Authorize(r, models.ManageSite()); err != nil {
		return web.Fail(err)
	}
	if permission := RequestPermission(r.Method, r.URL.Path); permission == "" {
		return web.Abort(403)
	} else if permission != "account" {
		if err := auth.Authorize(r, models.AdminPermissionRequired(permission)); err != nil {
			return web.Fail(err)
		}
	}
	inertia.EncryptHistory(r)
	return (accountmail.RequireVerification{}).Handle(r, next).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, nofollow")
}

func IsRequest(r *web.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/admin/") || r.URL.Path == "/admin"
}

func Failure(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() && web.StatusOf(err) == 409 {
		return web.Invalid("version", err.Error())
	}
	return web.Fail(err)
}

type LoadAccess struct{}

func (LoadAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		access, err := services.From(r).LoadAdminAccess(r, user)
		if err != nil {
			return web.Fail(err)
		}
		r = r.WithContext(models.WithAdminAccess(r, access))
	}
	return next(r)
}

// Explicitly deny new admin resources until their permission is assigned here.
func RequestPermission(method, path string) string {
	if path == "/admin" || path == "/admin/" {
		return "dashboard.view"
	}
	if path == "/admin/settings/mail" || strings.HasPrefix(path, "/admin/settings/mail/") {
		return "settings.manage"
	}
	parts := strings.Split(strings.TrimPrefix(path, "/admin/"), "/")
	read := method == "GET" || method == "HEAD"
	switch parts[0] {
	case "logout", "account":
		return "account"
	case "groups":
		return "access.manage"
	case "users":
		if read {
			return "users.view"
		}
		return "access.manage"
	case "posts", "comments", "categories", "settings", "pages", "albums", "crawlers":
		if read && !(parts[0] == "posts" && (strings.HasSuffix(path, "/create") || strings.HasSuffix(path, "/edit"))) {
			return parts[0] + ".view"
		}
		return parts[0] + ".manage"
	case "navigation", "navigation-menus", "navigation-targets":
		if read {
			return "navigation.view"
		}
		return "navigation.manage"
	case "visits":
		if read {
			return "visits.view"
		}
	}
	return ""
}
