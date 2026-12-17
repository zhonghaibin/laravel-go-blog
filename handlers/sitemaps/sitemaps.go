package sitemaps

import (
	"encoding/xml"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"app/models"
	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

const pageSize int64 = 1000
const namespace = "http://www.sitemaps.org/schemas/sitemap/0.9"

type Filters struct {
	Page string `json:"page"`
}

type sitemapIndex struct {
	XMLName   xml.Name      `xml:"sitemapindex"`
	Namespace string        `xml:"xmlns,attr"`
	Maps      []sitemapLink `xml:"sitemap"`
}

type sitemapLink struct {
	Location string `xml:"loc"`
}

type urlSet struct {
	XMLName   xml.Name     `xml:"urlset"`
	Namespace string       `xml:"xmlns,attr"`
	URLs      []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}

func Index(r *web.Request) *web.Response {
	site := services.From(r).SEO
	if !site.Indexable {
		return web.Abort(http.StatusNotFound)
	}
	pages, err := db.Table("posts").WhereEq("status", models.PostPublished).WhereEq("seo_noindex", false).
		SelectRaw("FLOOR((id - 1) / ?) + 1 AS page", pageSize).Distinct().OrderBy("page").Limit(50000).
		Get[struct{ Page int64 }](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(pages) >= 50000 {
		return web.Fail(errors.New("sitemap index exceeds 50000 entries"))
	}
	index := sitemapIndex{Namespace: namespace, Maps: []sitemapLink{{Location: site.URL("/sitemap-pages.xml")}}}
	for _, page := range pages {
		index.Maps = append(index.Maps, sitemapLink{Location: site.URL("/sitemap-posts.xml?page=" + strconv.FormatInt(page.Page, 10))})
	}
	contentPages, err := db.Table("pages").WhereEq("status", models.PagePublished).WhereEq("seo_noindex", false).
		SelectRaw("FLOOR((id - 1) / ?) + 1 AS page", pageSize).Distinct().OrderBy("page").Limit(50000).
		Get[struct{ Page int64 }](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(index.Maps)+len(contentPages) > 50000 {
		return web.Fail(errors.New("sitemap index exceeds 50000 entries"))
	}
	for _, page := range contentPages {
		index.Maps = append(index.Maps, sitemapLink{Location: site.URL("/sitemap-content-pages.xml?page=" + strconv.FormatInt(page.Page, 10))})
	}
	return xmlResponse(index)
}

func Pages(r *web.Request) *web.Response {
	site := services.From(r).SEO
	if !site.Indexable {
		return web.Abort(http.StatusNotFound)
	}
	return xmlResponse(urlSet{Namespace: namespace, URLs: []sitemapURL{{Location: site.URL("/")}}})
}

func Show(r *web.Request) *web.Response {
	site := services.From(r).SEO
	if !site.Indexable {
		return web.Abort(http.StatusNotFound)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	rawPage := filters.Page
	if rawPage == "" {
		rawPage = "1"
	}
	page, err := strconv.ParseInt(rawPage, 10, 64)
	if err != nil || page < 1 || page > math.MaxInt64/pageSize || strconv.FormatInt(page, 10) != rawPage {
		return web.Abort(http.StatusNotFound)
	}
	posts, err := db.Table("posts").Select("id", "updated_at").WhereEq("status", models.PostPublished).
		WhereEq("seo_noindex", false).WhereBetween("id", (page-1)*pageSize+1, page*pageSize).OrderBy("id").
		Get[struct {
		ID        int64
		UpdatedAt time.Time
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(posts) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	set := urlSet{Namespace: namespace, URLs: make([]sitemapURL, 0, len(posts))}
	for _, post := range posts {
		item := sitemapURL{Location: site.PostURL(post.ID)}
		if !post.UpdatedAt.IsZero() {
			item.Modified = post.UpdatedAt.UTC().Format(time.RFC3339)
		}
		set.URLs = append(set.URLs, item)
	}
	return xmlResponse(set)
}

func xmlResponse(document any) *web.Response {
	output, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(output)).WithHeader("Content-Type", "application/xml; charset=utf-8").WithHeader("Cache-Control", "no-cache")
}

func ContentPages(r *web.Request) *web.Response {
	site := services.From(r).SEO
	if !site.Indexable {
		return web.Abort(http.StatusNotFound)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	rawPage := filters.Page
	if rawPage == "" {
		rawPage = "1"
	}
	page, err := strconv.ParseInt(rawPage, 10, 64)
	if err != nil || page < 1 || page > math.MaxInt64/pageSize || strconv.FormatInt(page, 10) != rawPage {
		return web.Abort(http.StatusNotFound)
	}
	pages, err := db.Table("pages").Select("slug", "updated_at").WhereEq("status", models.PagePublished).
		WhereEq("seo_noindex", false).WhereBetween("id", (page-1)*pageSize+1, page*pageSize).OrderBy("id").
		Get[struct {
		Slug      string
		UpdatedAt time.Time
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(pages) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	set := urlSet{Namespace: namespace, URLs: make([]sitemapURL, 0, len(pages))}
	for _, page := range pages {
		item := sitemapURL{Location: site.URL((models.Page{Slug: page.Slug}).Path())}
		if !page.UpdatedAt.IsZero() {
			item.Modified = page.UpdatedAt.UTC().Format(time.RFC3339)
		}
		set.URLs = append(set.URLs, item)
	}
	return xmlResponse(set)
}
