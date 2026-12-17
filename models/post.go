package models

import (
	"context"
	"time"
	"unicode/utf8"

	"app/support/richtext"
	"go.laravel.com/auth"
)

const (
	PostDraft     = "draft"
	PostPublished = "published"
)

type Post struct {
	LikesCount      int64      `json:"likes_count" db:"-"`
	Liked           bool       `json:"liked" db:"-"`
	CommentsCount   int64      `json:"comments_count" db:"-"`
	CommentsEnabled bool       `json:"comments_enabled"`
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	Title           string     `json:"title"`
	Body            string     `json:"body"`
	BodyFormat      string     `json:"body_format" db:",default"`
	Summary         string     `json:"summary" db:",default"`
	SEOTitle        string     `json:"seo_title" db:",default"`
	SEODescription  string     `json:"seo_description" db:",default"`
	SEONoindex      bool       `json:"seo_noindex" db:",default"`
	Category        string     `json:"category" db:",default"`
	CategoryID      *int64     `json:"category_id"`
	Status          string     `json:"status" db:",default"`
	PublishedAt     *time.Time `json:"published_at"`
	Version         int64      `json:"version" db:",default"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	Excerpt         string     `json:"excerpt" db:"-"`
	ReadingMinutes  int        `json:"reading_minutes" db:"-"`
	User            *User      `json:"-" model:"belongs_to"`
}

func (post Post) ForReading() Post {
	document := richtext.Render(post.Body, post.BodyFormat)
	if post.BodyFormat == "html" {
		post.Body = richtext.Sanitize(post.Body)
	}
	post.Excerpt = post.Summary
	if post.Excerpt == "" {
		post.Excerpt = richtext.Excerpt(document.Text, 140)
	}
	post.ReadingMinutes = max(1, (utf8.RuneCountInString(document.Text)+399)/400)
	return post
}

func UpdatePost(post *Post) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return auth.Allow(HasAdminPermission(ctx, user, "posts.manage") || user.ID == post.UserID)
	}
}

func DeletePost(post *Post) auth.Ability[User] { return UpdatePost(post) }
