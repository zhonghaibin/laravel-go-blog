package publishedpages

import (
	"app/models"
	"app/services"
	"app/support/richtext"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	page, err := model.Query[models.Page]().WhereEq("status", models.PagePublished).FromRoute(r.WithContext(db.Writer(r)), "page")
	if err != nil {
		return web.Fail(err)
	}
	page = page.ForReading()
	document := richtext.Render(page.Body, page.BodyFormat)
	meta := services.From(r).SEO.Page(page)
	title := meta.Title
	if page.SEOTitle == "" {
		title += " · " + services.From(r).SEO.Name
	}
	props := inertia.Props{
		"page": map[string]any{"id": page.ID, "title": page.Title, "slug": page.Slug, "body": page.Body,
			"body_format": page.BodyFormat, "summary": page.Summary, "excerpt": page.Excerpt, "url": page.URL,
			"published_at": page.PublishedAt, "updated_at": page.UpdatedAt},
		"content_html": document.HTML, "headings": document.Headings,
		"seo": map[string]any{"title": title, "description": meta.Description, "canonical": services.From(r).SEO.URL(page.Path()), "robots": meta.Robots, "schemas": meta.Schemas},
	}
	var response *web.Response
	if r.ExpectsJSON() {
		response = web.JSON(props)
	} else {
		navigation, err := models.PublicNavigation(r)
		if err != nil {
			return web.Fail(err)
		}
		props["navigation"] = navigation
		meta.Title = title
		meta.TitleTemplate = "%s"
		head.Merge(r, meta)
		response = inertia.Render("Pages/Show", props)
	}
	response.WithHeader("Cache-Control", "no-store")
	if meta.Robots != "" {
		response.WithHeader("X-Robots-Tag", meta.Robots)
	}
	return response
}
