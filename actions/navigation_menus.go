package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type NavigationNode struct {
	ID           int64            `json:"id"`
	Label        string           `json:"label"`
	Kind         string           `json:"kind"`
	URL          string           `json:"url"`
	CategoryID   *int64           `json:"category_id"`
	PageID       *int64           `json:"page_id"`
	StaticKey    string           `json:"static_key"`
	ChildrenMode *string          `json:"children_mode"`
	Enabled      *bool            `json:"enabled"`
	OpenInNewTab *bool            `json:"open_in_new_tab"`
	Children     []NavigationNode `json:"children"`
}

func (n *NavigationNode) Rules() validation.Rules {
	return validation.For(n,
		rule.Field(&n.Enabled).Label(lang.Text("attributes.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.OpenInNewTab).Label(lang.Text("attributes.open_in_new_tab")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.ID, rule.Min(0).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.Label,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(50).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.label")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.Kind, rule.Required.Message(lang.Text("validation.required")), rule.In("link", "category", "page", "static").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.kind")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.URL, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.url")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.PageID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.page_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.StaticKey, rule.Max(30).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.static_key")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.ChildrenMode, rule.In("manual", "none", "categories").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.children_mode")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&n.Children, rule.Max(50).Message(lang.Text("validation.max.array"))).Label(lang.Text("attributes.children")).Invalid(lang.Text("validation.invalid")),
	)
}

type navigationEntry struct {
	item     models.NavigationItem
	path     string
	children []navigationEntry
}

func SaveNavigationMenu(ctx context.Context, position string, version int64, enabled *bool, nodes []NavigationNode) (models.NavigationMenu, error) {
	if position != "header" && position != "footer" {
		return models.NavigationMenu{}, web.Errorf(404, "%s", lang.Text("navigation.menu_missing"))
	}
	entries, err := prepareNavigationTree(position, nodes)
	if err != nil {
		return models.NavigationMenu{}, err
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.NavigationMenu, error) {
		menus, err := lockNavigationMenus(ctx)
		if err != nil {
			return models.NavigationMenu{}, err
		}
		var menu models.NavigationMenu
		for _, candidate := range menus {
			if candidate.Position == position {
				menu = candidate
			}
		}
		if menu.Version != version {
			return models.NavigationMenu{}, web.Errorf(409, "%s", lang.Text("navigation.menu_stale"))
		}
		oldItems, err := model.Query[models.NavigationItem]().WhereEq("position", position).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return models.NavigationMenu{}, err
		}
		old := map[int64]models.NavigationItem{}
		for _, item := range oldItems {
			old[item.ID] = item
		}
		saved := []models.NavigationItem{}
		retained := map[int64]bool{}
		var persist func([]navigationEntry, *int64) error
		persist = func(entries []navigationEntry, parentID *int64) error {
			for _, entry := range entries {
				item := entry.item
				item.ParentID = parentID
				if item.ID != 0 {
					previous, exists := old[item.ID]
					if !exists {
						return navigationInvalid(entry.path+".id", lang.Text("navigation.item_outside_menu"))
					}
					item.CreatedAt, item.Version = previous.CreatedAt, previous.Version+1
					retained[item.ID] = true
				} else {
					item.Version = 1
				}
				if err := loadNavigationTarget(ctx, &item); err != nil {
					return navigationPathError(entry.path, err)
				}
				var err error
				if item.ID == 0 {
					err = model.Create(ctx, &item)
				} else {
					err = model.Save(ctx, &item)
				}
				if err != nil {
					return err
				}
				saved = append(saved, item)
				if err := persist(entry.children, new(item.ID)); err != nil {
					return err
				}
			}
			return nil
		}
		if err := persist(entries, nil); err != nil {
			return models.NavigationMenu{}, err
		}
		removed := []int64{}
		for _, item := range oldItems {
			if !retained[item.ID] {
				removed = append(removed, item.ID)
			}
		}
		if len(removed) > 0 {
			if _, err := db.Table("navigation_items").WhereIn("id", removed).WhereNotNull("parent_id").Delete(ctx); err != nil {
				return models.NavigationMenu{}, err
			}
			if _, err := db.Table("navigation_items").WhereIn("id", removed).Delete(ctx); err != nil {
				return models.NavigationMenu{}, err
			}
		}
		if enabled != nil {
			menu.Enabled = *enabled
		}
		menu.Version++
		if err := model.Save(ctx, &menu); err != nil {
			return models.NavigationMenu{}, err
		}
		menu.Items = models.NavigationTree(saved)
		return menu, nil
	})
}

func prepareNavigationTree(position string, nodes []NavigationNode) ([]navigationEntry, error) {
	if len(nodes) > 50 {
		return nil, navigationInvalid("menus", lang.Text("navigation.max_roots"))
	}
	seen, total := map[int64]bool{}, 0
	var prepare func([]NavigationNode, int, string) ([]navigationEntry, error)
	prepare = func(nodes []NavigationNode, depth int, prefix string) ([]navigationEntry, error) {
		if len(nodes) > 50 {
			return nil, navigationInvalid(prefix, lang.Text("navigation.max_siblings"))
		}
		entries := []navigationEntry{}
		for i, node := range nodes {
			path := fmt.Sprintf("%s.%d", prefix, i)
			total++
			if total > 200 {
				return nil, navigationInvalid("menus", lang.Text("navigation.max_items"))
			}
			if node.ID > 0 && seen[node.ID] {
				return nil, navigationInvalid(path+".id", lang.Text("navigation.duplicate_item"))
			}
			if node.ID > 0 {
				seen[node.ID] = true
			}
			item := models.NavigationItem{ID: node.ID, Enabled: true, ChildrenMode: "manual"}
			input := NavigationInput{Label: node.Label, Kind: node.Kind, URL: node.URL, CategoryID: node.CategoryID, PageID: node.PageID,
				StaticKey: node.StaticKey, ChildrenMode: node.ChildrenMode, Enabled: node.Enabled, OpenInNewTab: node.OpenInNewTab, Position: position, SortOrder: new(i)}
			if err := FillNavigationItem(&item, input); err != nil {
				return nil, navigationPathError(path, err)
			}
			if depth == 2 && (len(node.Children) > 0 || item.ChildrenMode == "categories") {
				return nil, navigationInvalid(path+".children", lang.Text("navigation.max_depth"))
			}
			if item.ChildrenMode != "manual" && len(node.Children) > 0 {
				return nil, navigationInvalid(path+".children", lang.Text("navigation.manual_children_only"))
			}
			children, err := prepare(node.Children, depth+1, path+".children")
			if err != nil {
				return nil, err
			}
			entries = append(entries, navigationEntry{item: item, path: path, children: children})
		}
		return entries, nil
	}
	return prepare(nodes, 1, "menus")
}

func navigationPathError(path string, err error) error {
	if input, ok := err.(*web.InputError); ok {
		fields := make(validation.Errors, 0, len(input.Fields))
		for _, field := range input.Fields {
			field.Field = path + "." + field.Field
			fields = append(fields, field)
		}
		return &web.InputError{Fields: fields}
	}
	return err
}
