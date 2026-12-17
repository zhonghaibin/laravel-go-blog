package services

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
	"app/support/crawler"
	"app/support/seo"
)

type Services struct {
	Crawler           *crawler.Client
	CrawlerQueue      string
	CrawlerQueueReady bool
	Realtime          map[string]any
	Mail              models.MailSetting
	LoadMailSettings  func(context.Context) (models.MailSetting, error)
	SEO               seo.Site
	Site              models.SiteSetting
	LoadSiteSettings  func(context.Context) (models.SiteSetting, error)
	LoadAdminAccess   func(context.Context, *models.User) (models.AdminAccess, error)
}

type siteContextKey struct{}

func New(env *config.Env, app *laravel.App) Services {
	name := strings.TrimSpace(env.String("SITE_NAME", lang.Text("frontend.brand.default_name")))
	if name == "" {
		name = lang.Text("frontend.brand.default_name")
	}
	description := strings.TrimSpace(env.String("SITE_DESCRIPTION", lang.Text("frontend.brand.default_description")))
	if description == "" {
		description = lang.Text("frontend.brand.default_description")
	}
	connection := app.Config().Broadcasting.Connections[app.Config().Broadcasting.Connection]
	realtime := map[string]any{"enabled": false}
	publicURL := strings.TrimSpace(env.String("REVERB_PUBLIC_URL", ""))
	if publicURL == "" {
		publicURL = connection.URL
	}
	endpoint, err := url.Parse(publicURL)
	if err == nil && endpoint.Hostname() != "" && (endpoint.Scheme == "http" || endpoint.Scheme == "https") && connection.Driver == "reverb" && connection.Key != "" {
		port := 80
		if endpoint.Scheme == "https" {
			port = 443
		}
		valid := true
		if endpoint.Port() != "" {
			port, err = strconv.Atoi(endpoint.Port())
			valid = err == nil && port > 0 && port <= 65535
		}
		if valid {
			realtime = map[string]any{"enabled": true, "key": connection.Key, "host": endpoint.Hostname(), "port": port, "scheme": endpoint.Scheme}
		}
	}
	crawlQueue := env.String("CRAWLER_QUEUE_CONNECTION", "database")
	crawlConnection, crawlConfigured := app.Config().Queue.Connections[crawlQueue]
	return Services{
		Crawler: crawler.NewClient(), CrawlerQueue: crawlQueue, CrawlerQueueReady: crawlConfigured && crawlConnection.Driver != "sync" && crawlConnection.Driver != "discard",
		Realtime:         realtime,
		LoadAdminAccess:  models.LoadAdminAccess,
		LoadMailSettings: func(ctx context.Context) (models.MailSetting, error) { return model.Find[models.MailSetting](ctx, 1) },
		SEO:              seo.Site{Name: name, Description: description, BaseURL: strings.TrimRight(app.Config().App.URL, "/"), Image: strings.TrimSpace(env.String("SITE_SEO_IMAGE", "")), Indexable: env.Bool("SITE_INDEXABLE", true)},
		Site:             models.SiteSetting{ShowActiveUsers: true, ShowPopularPosts: true, ShowLatestComments: true, CommentsEnabled: true, CommentsRequireApproval: true, RegistrationOpen: true, FooterText: lang.Text("frontend.brand.default_footer")},
		LoadSiteSettings: func(ctx context.Context) (models.SiteSetting, error) { return model.Find[models.SiteSetting](ctx, 1) },
	}
}

func From(ctx context.Context) *Services {
	if scoped, ok := ctx.Value(siteContextKey{}).(*Services); ok {
		return scoped
	}
	return laravel.ServicesOf[*Services](ctx)
}

func WithSite(ctx context.Context, settings models.SiteSetting) context.Context {
	scoped := *From(ctx)
	scoped.Site = settings
	if settings.Configured {
		scoped.SEO.Name, scoped.SEO.Description = settings.Name, settings.Description
		scoped.SEO.Image, scoped.SEO.Indexable = settings.Image, settings.Indexable
	}
	if scoped.Site.FooterText == "" {
		scoped.Site.FooterText = lang.Text("frontend.brand.default_footer")
	}
	return context.WithValue(models.WithEmailVerification(ctx, settings.RequireEmailVerification), siteContextKey{}, &scoped)
}

func WithMail(ctx context.Context, settings models.MailSetting) context.Context {
	scoped := *From(ctx)
	scoped.Mail = settings
	return context.WithValue(ctx, siteContextKey{}, &scoped)
}
