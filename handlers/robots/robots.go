package robots

import (
	"app/services"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	site := services.From(r).SEO
	body := "User-agent: *\nAllow: /\n\nSitemap: " + site.URL("/sitemap.xml") + "\n"
	if !site.Indexable {
		body = "User-agent: *\nDisallow: /\n"
	}
	return web.Text(body).WithHeader("Content-Type", "text/plain; charset=utf-8").WithHeader("Cache-Control", "no-cache")
}
