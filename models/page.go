package models

import (
	"time"

	"app/support/richtext"
)

const (
	PageDraft     = "draft"
	PagePublished = "published"
)

type Page struct {
	ID             int64      `json:"id"`
	UserID         *int64     `json:"-"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	Body           string     `json:"body"`
	BodyFormat     string     `json:"body_format" db:",default"`
	Summary        string     `json:"summary" db:",default"`
	Status         string     `json:"status" db:",default"`
	SEOTitle       string     `json:"seo_title" db:",default"`
	SEODescription string     `json:"seo_description" db:",default"`
	SEONoindex     bool       `json:"seo_noindex" db:",default"`
	PublishedAt    *time.Time `json:"published_at"`
	Version        int64      `json:"version" db:",default"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Excerpt        string     `json:"excerpt" db:"-"`
	URL            string     `json:"url" db:"-"`
	User           *User      `json:"-" model:"belongs_to"`
}

func (page Page) Path() string { return "/pages/" + page.Slug }

func (page Page) ForReading() Page {
	document := richtext.Render(page.Body, page.BodyFormat)
	if page.BodyFormat == "html" {
		page.Body = richtext.Sanitize(page.Body)
	}
	page.Excerpt = page.Summary
	if page.Excerpt == "" {
		page.Excerpt = richtext.Excerpt(document.Text, 140)
	}
	page.URL = page.Path()
	return page
}
