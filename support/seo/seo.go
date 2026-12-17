package seo

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"

	"app/lang"
	"app/models"
)

type Site struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	BaseURL     string `json:"url"`
	Image       string `json:"image"`
	Indexable   bool   `json:"indexable"`
}

func (s Site) Validate() error {
	origin, err := url.Parse(s.BaseURL)
	if err != nil || !httpURL(origin) || origin.User != nil || origin.RawQuery != "" || origin.ForceQuery || strings.Contains(s.BaseURL, "#") || (origin.Path != "" && origin.Path != "/") || len(s.BaseURL) > 512 {
		return errors.New(lang.Text("seo.invalid_app_url"))
	}
	if s.Image != "" {
		image, err := url.Parse(s.Image)
		if err != nil || !httpURL(image) || image.User != nil {
			return errors.New(lang.Text("seo.invalid_image_url"))
		}
	}
	return nil
}

func httpURL(u *url.URL) bool {
	return u != nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.Opaque == ""
}

func (s Site) URL(path string) string {
	return strings.TrimRight(s.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
}

func (s Site) PostURL(id int64) string {
	return s.URL("/posts/" + strconv.FormatInt(id, 10))
}

func (s Site) Defaults() head.Head {
	h := head.Head{Title: s.Name, TitleTemplate: "%s · " + strings.ReplaceAll(s.Name, "%s", "％s"), Description: s.Description, SiteName: s.Name, Type: "website", TwitterCard: "summary", Meta: map[string]string{"og:locale": "zh_CN"}}
	if s.Image != "" {
		h.Images = []head.Image{{URL: s.Image, Alt: s.Name}}
		h.TwitterCard = "summary_large_image"
	}
	if !s.Indexable {
		h.Robots = "noindex, nofollow"
	}
	return h
}

func (s Site) Post(post models.Post, author string) head.Head {
	if post.Excerpt == "" {
		post = post.ForReading()
	}
	title, description := post.SEOTitle, post.SEODescription
	if title == "" {
		title = post.Title
	}
	if description == "" {
		description = post.Excerpt
	}
	if title == "" {
		title = s.Name
	}
	if description == "" {
		description = s.Description
	}
	if author == "" {
		author = lang.Text("common.author")
	}
	canonical := s.PostURL(post.ID)
	h := head.Head{Title: title, Description: description, Canonical: head.CanonicalURL(canonical), Type: "article"}
	if post.SEOTitle != "" {
		h.TitleTemplate = "%s"
	}
	if !s.Indexable || post.Status != models.PostPublished || post.SEONoindex {
		h.Robots = "noindex, nofollow"
		return h
	}
	article := jsonld.Thing{"@type": "Article", "headline": title, "description": description, "url": canonical, "mainEntityOfPage": canonical, "inLanguage": "zh-CN", "author": jsonld.Thing{"@type": "Person", "name": author}}
	if !post.UpdatedAt.IsZero() {
		article["dateModified"] = post.UpdatedAt.UTC().Format(time.RFC3339)
	}
	published := post.CreatedAt
	if post.PublishedAt != nil {
		published = *post.PublishedAt
	}
	if !published.IsZero() {
		article["datePublished"] = published.UTC().Format(time.RFC3339)
	}
	if s.Image != "" {
		article["image"] = s.Image
	}
	h.Schemas = []head.Schema{article}
	return h
}

func (s Site) Listing(page int, category, search string) head.Head {
	query := url.Values{}
	if page > 1 {
		query.Set("page", strconv.Itoa(page))
	}
	if category != "" {
		query.Set("category", category)
	}
	if search != "" {
		query.Set("search", search)
	}
	canonical := s.URL("/")
	if len(query) > 0 {
		canonical += "?" + query.Encode()
	}
	h := head.Head{Title: lang.Text("seo.posts_title"), Description: s.Description, Canonical: head.CanonicalURL(canonical)}
	if category != "" {
		h.Title = lang.Text("seo.category_posts", category)
	}
	if search != "" {
		h.Robots = "noindex, follow"
	}
	if !s.Indexable {
		h.Robots = "noindex, nofollow"
	}
	return h
}

func (s Site) Page(page models.Page) head.Head {
	page = page.ForReading()
	title, description := page.SEOTitle, page.SEODescription
	if title == "" {
		title = page.Title
	}
	if description == "" {
		description = page.Excerpt
	}
	if description == "" {
		description = s.Description
	}
	canonical := s.URL(page.Path())
	h := head.Head{Title: title, Description: description, Canonical: head.CanonicalURL(canonical), Type: "website"}
	if page.SEOTitle != "" {
		h.TitleTemplate = "%s"
	}
	if !s.Indexable || page.Status != models.PagePublished || page.SEONoindex {
		h.Robots = "noindex, nofollow"
		return h
	}
	document := jsonld.Thing{"@type": "WebPage", "name": title, "description": description, "url": canonical, "inLanguage": "zh-CN"}
	if !page.UpdatedAt.IsZero() {
		document["dateModified"] = page.UpdatedAt.UTC().Format(time.RFC3339)
	}
	if page.PublishedAt != nil {
		document["datePublished"] = page.PublishedAt.UTC().Format(time.RFC3339)
	}
	h.Schemas = []head.Schema{document}
	return h
}
