package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/model"
)

type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	NameKey     string    `json:"-"`
	Description string    `json:"description" db:",default"`
	SortOrder   int       `json:"sort_order" db:",default"`
	IsVisible   bool      `json:"is_visible" db:",default"`
	IsDefault   bool      `json:"is_default" db:",default"`
	Version     int64     `json:"version" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	PostsCount  int64     `json:"posts_count" db:"-"`
}

func CategoryKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func CategoryOptions(ctx context.Context) ([]Category, error) {
	query := model.Query[Category]()
	if user := CurrentUser(ctx); !HasAdminPermission(ctx, user, "posts.manage") {
		query = query.WhereEq("is_visible", true)
	}
	return query.OrderBy("sort_order").OrderBy("id").Get(ctx)
}
