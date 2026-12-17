package bootstrap

import (
	"app/lang"
	"context"
	"html/template"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/accountmail"
	"app/support/adminaccess"
	"app/support/legacy"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) { cfg.Mail.Mailer = "site" },
		Mailers: map[string]mail.Transport{
			legacy.Mailer: accountmail.Transport{Load: func(ctx context.Context) (models.MailSetting, error) {
				return services.From(ctx).LoadMailSettings(ctx)
			}},
			"site": accountmail.Transport{Load: func(ctx context.Context) (models.MailSetting, error) {
				return services.From(ctx).LoadMailSettings(ctx)
			}},
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(legacy.Paths{})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(adminaccess.LoadAccess{})
			m.Web.Append(web.MiddlewareFunc(seoMetadata))

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:     resources.Views,
		ViewFuncs: func(context.Context) template.FuncMap { return template.FuncMap{"trans": lang.Text} },
		Head:      head.Config{Errors: func(status int) head.Head { return head.Head{Robots: "noindex, nofollow"} }},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if current := models.CurrentUser(r); current != nil {
		user = map[string]any{"id": current.ID, "name": current.Name, "is_admin": current.IsAdmin, "admin_permissions": models.AccessFor(r, current).Permissions, "can_access_admin": models.CanAccessAdmin(r, current), "admin_url": models.AdminHome(r, current), "avatar_url": current.AvatarURL, "email_verified": current.HasVerifiedEmail(), "email": current.Email}
	}

	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"site":      map[string]any{"name": services.From(r).SEO.Name, "description": services.From(r).SEO.Description, "footer_text": services.From(r).Site.FooterText, "registration_open": services.From(r).Site.RegistrationOpen, "comments_enabled": services.From(r).Site.CommentsEnabled, "require_email_verification": models.EmailVerificationRequired(r), "mail_available": services.From(r).Mail.Available()},
		"auth.user": user,
		"realtime":  services.From(r).Realtime,
	}, nil
}

func seoMetadata(r *web.Request, next web.Next) *web.Response {
	path := legacy.Path(r.URL.Path)
	settings, err := services.From(r).LoadSiteSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	r = r.WithContext(services.WithSite(r, settings))
	mailSettings, err := services.From(r).LoadMailSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	r = r.WithContext(services.WithMail(r, mailSettings))
	site := services.From(r).SEO
	if err := site.Validate(); err != nil {
		return web.Fail(err)
	}
	head.Merge(r, site.Defaults())
	private := path == "/broadcasting/auth" || strings.HasSuffix(path, "/like") || strings.HasPrefix(path, "/account") || strings.HasPrefix(path, "/email/") || strings.HasPrefix(path, "/reset-password") || path == "/forgot-password" || strings.HasPrefix(path, "/comments/") || strings.HasSuffix(path, "/comments") || strings.HasPrefix(path, "/members/") || path == "/admin" || strings.HasPrefix(path, "/admin/") || path == "/login" || path == "/register" || path == "/session" || path == "/manage" || path == "/posts/create" || strings.HasSuffix(path, "/edit")
	if private {
		head.Merge(r, head.Head{Robots: "noindex, nofollow"})
	}
	response := next(r)
	if models.CurrentUser(r) != nil {
		response.WithHeader("Cache-Control", "private, no-store")
	}
	if private {
		response.WithHeader("Cache-Control", "private, no-store").WithHeader("Referrer-Policy", "no-referrer")
	}
	if private || !site.Indexable || response.Status >= 400 {
		response.WithHeader("X-Robots-Tag", "noindex, nofollow")
	}
	return response
}
