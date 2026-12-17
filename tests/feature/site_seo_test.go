package feature_test

import (
	"encoding/xml"
	"fmt"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
	"go.laravel.com/db"
)

func TestSiteSEOConfigurationAndRobotsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	site := &services.From(client.Context()).SEO
	site.Name, site.Description, site.BaseURL, site.Indexable = "自定义博客", "站点描述", "https://site.example.com", true
	client.Get("/login").AssertOK().AssertTitle("登录 · 自定义博客").
		AssertMeta("description", "站点描述").AssertMeta("og:site_name", "自定义博客").
		AssertMeta("robots", "noindex, nofollow").AssertHeader("X-Robots-Tag", "noindex, nofollow")
	client.Get("/register").AssertOK().AssertMeta("robots", "noindex, nofollow")
	client.Get("/missing").AssertNotFound().AssertMeta("robots", "noindex, nofollow").AssertHeader("X-Robots-Tag", "noindex, nofollow")
	client.Get("/robots.txt").AssertOK().AssertHeader("Content-Type", "text/plain; charset=utf-8").AssertSee("Sitemap: https://site.example.com/sitemap.xml")
	response := client.Get("/sitemap-pages.xml").AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8")
	var set struct {
		XMLName xml.Name
		URLs    []struct {
			Location string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(response.Body), &set); err != nil {
		t.Fatal(err)
	}
	if set.XMLName.Space != "http://www.sitemaps.org/schemas/sitemap/0.9" || len(set.URLs) != 1 || set.URLs[0].Location != "https://site.example.com/" {
		t.Fatalf("unexpected sitemap: %#v", set)
	}
	for _, page := range []string{"0", "-1", "abc", "01", "9223372036854775807"} {
		client.Get("/sitemap-posts.xml?page=" + page).AssertNotFound()
	}
	site.Indexable = false
	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /").AssertDontSee("Sitemap:")
	client.Get("/sitemap.xml").AssertNotFound()
	client.Get("/sitemap-pages.xml").AssertNotFound()
	client.Get("/sitemap-posts.xml?page=1").AssertNotFound()
}

func TestSiteSEOInvalidInputsRejectedWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t).ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 123, Name: "作者"})
	client.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文", "seo_title": strings.Repeat("字", 71)}).AssertUnprocessable().AssertInvalid("seo_title")
	client.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文", "seo_description": strings.Repeat("字", 201)}).AssertUnprocessable().AssertInvalid("seo_description")
	client.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文", "seo_noindex": "invalid"}).AssertUnprocessable()
}

func TestSiteSEOSettingsPersistAndControlDiscovery(t *testing.T) {
	client := tests.New(t)
	site := &services.From(client.Context()).SEO
	site.BaseURL, site.Indexable = "https://site.example.com", true
	user := client.Create(factories.User)
	author := client.ActingAs(&user)
	post := author.PostJSON("/posts", map[string]any{"title": "原标题", "body": "正文", "seo_title": "搜索标题", "seo_description": "搜索描述", "seo_noindex": true}).AssertCreated().JSON[models.Post]()
	path := fmt.Sprintf("/posts/%d", post.ID)
	shard := fmt.Sprintf("/sitemap-posts.xml?page=%d", (post.ID-1)/1000+1)
	client.Get(path).AssertOK().AssertTitle("搜索标题").AssertMeta("description", "搜索描述").AssertMeta("robots", "noindex, nofollow").AssertHeader("X-Robots-Tag", "noindex, nofollow").AssertLink("canonical", site.PostURL(post.ID))
	client.Get("/sitemap.xml").AssertOK().AssertDontSee(shard)
	client.Get("/feed.xml").AssertOK().AssertDontSee("原标题")
	author.PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version, "seo_noindex": false}).AssertOK().AssertJSONPath("seo_title", "搜索标题").AssertJSONPath("seo_noindex", false)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "seo_noindex": false, "seo_title": "搜索标题"})
	client.Get("/sitemap.xml").AssertOK().AssertSee(site.URL(shard))
	client.Get(shard).AssertOK().AssertSee(site.PostURL(post.ID))
	client.Get(path).AssertOK().AssertMetaMissing("robots").AssertSchema("Article")
	client.Get("/feed.xml").AssertOK().AssertSee("原标题")
	client.Get("/posts?search=原标题").AssertOK().AssertMeta("robots", "noindex, follow")
	other := client.Create(factories.User)
	client.ActingAs(&other).PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version + 1, "seo_title": "恶意修改"}).AssertForbidden()
	author.PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version + 1, "seo_title": "", "seo_description": ""}).AssertOK().AssertJSONPath("seo_title", "").AssertJSONPath("seo_description", "")
	author.PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version + 2, "status": "draft"}).AssertOK()
	client.Get("/sitemap.xml").AssertOK().AssertDontSee(shard)
	client.Get(shard).AssertNotFound()
}
