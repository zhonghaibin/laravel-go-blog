package models

import (
	"context"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
	"app/support/legacy"
)

type NavigationMenu struct {
	ID        int64            `json:"id"`
	Position  string           `json:"position"`
	Enabled   bool             `json:"enabled"`
	Version   int64            `json:"version"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	Items     []NavigationItem `json:"items" db:"-"`
}

type NavigationItem struct {
	ID           int64            `json:"id"`
	Label        string           `json:"label"`
	Kind         string           `json:"kind"`
	URL          string           `json:"url" db:",default"`
	CategoryID   *int64           `json:"category_id"`
	PageID       *int64           `json:"page_id"`
	StaticKey    string           `json:"static_key" db:",default"`
	ParentID     *int64           `json:"parent_id"`
	ChildrenMode string           `json:"children_mode" db:",default"`
	Position     string           `json:"position"`
	SortOrder    int              `json:"sort_order" db:",default"`
	Enabled      bool             `json:"enabled" db:",default"`
	OpenInNewTab bool             `json:"open_in_new_tab" db:",default"`
	Version      int64            `json:"version" db:",default"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
	Href         string           `json:"href" db:"-"`
	Rel          string           `json:"rel" db:"-"`
	Children     []NavigationItem `json:"children" db:"-"`
	Category     *Category        `json:"-" model:"belongs_to"`
	Page         *Page            `json:"-" model:"belongs_to"`
}

type StaticNavigation struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

func StaticNavigationOptions() []StaticNavigation {
	return []StaticNavigation{
		{"home", lang.Text("titles.home"), "/"}, {"posts", lang.Text("titles.all_posts"), "/posts"}, {"account", lang.Text("titles.account"), "/account"},
		{"login", lang.Text("titles.login"), "/login"}, {"register", lang.Text("titles.register"), "/register"}, {"write", lang.Text("titles.publish_post"), "/posts/create"},
		{"messages", lang.Text("titles.messages"), "/account/messages"}, {"feed", lang.Text("titles.feed"), "/feed.xml"}, {"sitemap", lang.Text("titles.sitemap"), "/sitemap.xml"},
		{"albums", lang.Text("titles.albums"), "/albums"},
	}
}

func StaticNavigationURL(key string) string {
	for _, item := range StaticNavigationOptions() {
		if item.Key == key {
			return item.URL
		}
	}
	return ""
}

func (item NavigationItem) ForDisplay() NavigationItem {
	item.Href, item.Rel = "", ""
	switch item.Kind {
	case "link":
		if ValidNavigationURL(item.URL) {
			item.Href = legacy.NavigationURL(item.URL)
		}
	case "category":
		if item.Category != nil {
			item.Href = "/?" + url.Values{"category": {item.Category.Name}}.Encode()
		}
	case "page":
		if item.Page != nil {
			item.Href = item.Page.Path()
		}
	case "static":
		item.Href = StaticNavigationURL(item.StaticKey)
	}
	if item.OpenInNewTab {
		item.Rel = "noopener noreferrer"
	}
	if item.Children == nil {
		item.Children = []NavigationItem{}
	}
	return item
}

func NavigationTree(items []NavigationItem) []NavigationItem {
	ordered := append([]NavigationItem(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].SortOrder != ordered[j].SortOrder {
			return ordered[i].SortOrder < ordered[j].SortOrder
		}
		return ordered[i].ID < ordered[j].ID
	})
	children := map[int64][]NavigationItem{}
	roots := []NavigationItem{}
	for _, item := range ordered {
		item = item.ForDisplay()
		item.Children = []NavigationItem{}
		if item.ParentID == nil {
			roots = append(roots, item)
		} else {
			children[*item.ParentID] = append(children[*item.ParentID], item)
		}
	}
	for i := range roots {
		for _, child := range children[roots[i].ID] {
			if child.Position == roots[i].Position {
				roots[i].Children = append(roots[i].Children, child)
			}
		}
	}
	return roots
}

func PublicNavigation(ctx context.Context) ([]NavigationItem, error) {
	positions := db.Table("navigation_menus").WhereEq("enabled", true).Select("position")
	items, err := model.Query[NavigationItem]().With("category").WhereEq("enabled", true).
		WhereIn("position", positions).OrderBy("position").OrderBy("sort_order").OrderBy("id").Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	if err := LoadNavigationPages(db.Writer(ctx), items); err != nil {
		return nil, err
	}
	visible := make([]NavigationItem, 0, len(items))
	for _, item := range items {
		if item.Kind == "category" && (item.Category == nil || !item.Category.IsVisible) {
			continue
		}
		if item.Kind == "page" && (item.Page == nil || item.Page.Status != PagePublished) {
			continue
		}
		if item.ForDisplay().Href == "" {
			continue
		}
		visible = append(visible, item)
	}
	tree := NavigationTree(visible)
	var categories []Category
	for _, root := range tree {
		if root.ChildrenMode == "categories" {
			categories, err = model.Query[Category]().WhereEq("is_visible", true).OrderBy("sort_order").OrderBy("id").Get(db.Writer(ctx))
			if err != nil {
				return nil, err
			}
			break
		}
	}
	for i := range tree {
		switch tree[i].ChildrenMode {
		case "none":
			tree[i].Children = []NavigationItem{}
		case "categories":
			tree[i].Children = []NavigationItem{}
			for _, category := range categories {
				child := NavigationItem{ID: -category.ID, ParentID: new(tree[i].ID), Label: category.Name, Kind: "category", CategoryID: new(category.ID), Category: &category, Position: tree[i].Position, Enabled: true}
				tree[i].Children = append(tree[i].Children, child.ForDisplay())
			}
		}
	}
	return tree, nil
}

func ValidNavigationURL(raw string) bool {
	if raw == "" || strings.Contains(raw, "\\") || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || parsed.Opaque != "" {
		return false
	}
	decoded, err := url.PathUnescape(parsed.EscapedPath())
	if err != nil || strings.Contains(decoded, "\\") || strings.IndexFunc(decoded, unicode.IsControl) >= 0 {
		return false
	}
	if parsed.IsAbs() {
		return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != ""
	}
	return parsed.Host == "" && strings.HasPrefix(decoded, "/") && !strings.HasPrefix(decoded, "//")
}
func LoadNavigationPages(ctx context.Context, items []NavigationItem) error {
	ids := []int64{}
	for _, item := range items {
		if item.PageID != nil {
			ids = append(ids, *item.PageID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	pages, err := db.Table("pages").Select("id", "slug", "status").WhereIn("id", ids).Get[Page](ctx)
	if err != nil {
		return err
	}
	byID := map[int64]*Page{}
	for _, page := range pages {
		byID[page.ID] = &page
	}
	for i := range items {
		if items[i].PageID != nil {
			items[i].Page = byID[*items[i].PageID]
		}
	}
	return nil
}
