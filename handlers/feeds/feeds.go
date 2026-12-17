package feeds

import (
	"encoding/xml"
	"time"

	"app/models"
	"app/services"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type rss struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel channel  `xml:"channel"`
}
type channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Language    string `xml:"language"`
	Items       []item `xml:"item"`
}
type item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Category    string `xml:"category"`
	PubDate     string `xml:"pubDate"`
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().WhereEq("status", models.PostPublished).WhereEq("seo_noindex", false).Latest("published_at").OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	site := services.From(r).SEO
	feed := rss{Version: "2.0", Channel: channel{Title: site.Name, Link: site.URL("/"), Description: site.Description, Language: "zh-CN", Items: []item{}}}
	for _, post := range posts {
		post = post.ForReading()
		published := post.CreatedAt
		if post.PublishedAt != nil {
			published = *post.PublishedAt
		}
		link := site.PostURL(post.ID)
		feed.Channel.Items = append(feed.Channel.Items, item{Title: post.Title, Link: link, GUID: link, Description: post.Excerpt, Category: post.Category, PubDate: published.Format(time.RFC1123Z)})
	}
	output, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(output)).WithHeader("Content-Type", "application/rss+xml; charset=utf-8").WithHeader("Cache-Control", "no-cache")
}
