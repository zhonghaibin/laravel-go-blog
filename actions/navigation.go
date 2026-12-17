package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type NavigationInput struct {
	Label        string                       `json:"label"`
	Kind         string                       `json:"kind"`
	URL          string                       `json:"url"`
	CategoryID   *int64                       `json:"category_id"`
	PageID       *int64                       `json:"page_id"`
	StaticKey    string                       `json:"static_key"`
	ParentID     validation.Sometimes[*int64] `json:"parent_id"`
	ChildrenMode *string                      `json:"children_mode"`
	Position     string                       `json:"position"`
	SortOrder    *int                         `json:"sort_order"`
	Enabled      *bool                        `json:"enabled"`
	OpenInNewTab *bool                        `json:"open_in_new_tab"`
	Version      int64                        `json:"version"`
}

type NavigationState struct {
	Menus []models.NavigationMenu `json:"menus"`
	Items []models.NavigationItem `json:"items"`
}

func ReadNavigation(ctx context.Context) (NavigationState, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (NavigationState, error) {
		menus, err := model.Query[models.NavigationMenu]().OrderBy("id").SharedLock().Get(ctx)
		if err != nil {
			return NavigationState{}, err
		}
		items, err := model.Query[models.NavigationItem]().With("category").OrderBy("position").OrderBy("sort_order").OrderBy("id").Get(ctx)
		if err != nil {
			return NavigationState{}, err
		}
		if err := models.LoadNavigationPages(ctx, items); err != nil {
			return NavigationState{}, err
		}
		for i := range items {
			items[i] = items[i].ForDisplay()
		}
		tree := models.NavigationTree(items)
		for i := range menus {
			menus[i].Items = []models.NavigationItem{}
			for _, root := range tree {
				if root.Position == menus[i].Position {
					menus[i].Items = append(menus[i].Items, root)
				}
			}
		}
		return NavigationState{Menus: menus, Items: items}, nil
	})
}

func CreateNavigationItem(ctx context.Context, form NavigationInput) (models.NavigationItem, error) {
	candidate := models.NavigationItem{Enabled: true, Version: 1, ChildrenMode: "manual"}
	if err := FillNavigationItem(&candidate, form); err != nil {
		return models.NavigationItem{}, err
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.NavigationItem, error) {
		menus, err := lockNavigationMenus(ctx)
		if err != nil {
			return models.NavigationItem{}, err
		}
		item := candidate
		if err := checkNavigationParent(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		if err := checkNavigationCapacity(ctx, &item, 0); err != nil {
			return models.NavigationItem{}, err
		}
		if err := loadNavigationTarget(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		if err := model.Create(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		if err := advanceNavigationMenus(ctx, menus, item.Position); err != nil {
			return models.NavigationItem{}, err
		}
		return item.ForDisplay(), nil
	})
}

func UpdateNavigationItem(ctx context.Context, id int64, form NavigationInput) (models.NavigationItem, error) {
	if err := FillNavigationItem(&models.NavigationItem{}, form); err != nil {
		return models.NavigationItem{}, err
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.NavigationItem, error) {
		menus, err := lockNavigationMenus(ctx)
		if err != nil {
			return models.NavigationItem{}, err
		}
		item, err := model.Query[models.NavigationItem]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return models.NavigationItem{}, err
		}
		if item.Version != form.Version {
			return models.NavigationItem{}, web.Errorf(409, "%s", lang.Text("navigation.stale"))
		}
		oldPosition := item.Position
		if err := FillNavigationItem(&item, form); err != nil {
			return models.NavigationItem{}, err
		}
		if err := checkNavigationParent(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		hasChildren, err := model.Query[models.NavigationItem]().WhereEq("parent_id", item.ID).Exists(ctx)
		if err != nil {
			return models.NavigationItem{}, err
		}
		if hasChildren && (item.ParentID != nil || item.ChildrenMode != "manual") {
			return models.NavigationItem{}, web.Errorf(409, "%s", lang.Text("navigation.has_children_update"))
		}
		incomingChildren := 0
		if hasChildren && oldPosition != item.Position {
			incomingChildren, err = model.Query[models.NavigationItem]().WhereEq("parent_id", item.ID).Count(ctx)
			if err != nil {
				return models.NavigationItem{}, err
			}
		}
		if err := checkNavigationCapacity(ctx, &item, incomingChildren); err != nil {
			return models.NavigationItem{}, err
		}
		if err := loadNavigationTarget(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		item.Version++
		if err := model.Save(ctx, &item); err != nil {
			return models.NavigationItem{}, err
		}
		if hasChildren && oldPosition != item.Position {
			if _, err := db.Table("navigation_items").WhereEq("parent_id", item.ID).Update(ctx, db.Values{
				"position": item.Position, "version": db.Raw("version + 1"), "updated_at": date.Now(ctx),
			}); err != nil {
				return models.NavigationItem{}, err
			}
		}
		if err := advanceNavigationMenus(ctx, menus, oldPosition, item.Position); err != nil {
			return models.NavigationItem{}, err
		}
		return item.ForDisplay(), nil
	})
}

func DeleteNavigationItem(ctx context.Context, id, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		menus, err := lockNavigationMenus(ctx)
		if err != nil {
			return err
		}
		item, err := model.Query[models.NavigationItem]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if item.Version != version {
			return web.Errorf(409, "%s", lang.Text("navigation.stale_delete"))
		}
		hasChildren, err := model.Query[models.NavigationItem]().WhereEq("parent_id", item.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasChildren {
			return web.Errorf(409, "%s", lang.Text("navigation.has_children_delete"))
		}
		if err := model.Delete(ctx, &item); err != nil {
			return err
		}
		return advanceNavigationMenus(ctx, menus, item.Position)
	})
}

func FillNavigationItem(item *models.NavigationItem, form NavigationInput) error {
	item.Label, item.Kind, item.Position = strings.TrimSpace(form.Label), form.Kind, form.Position
	item.URL, item.CategoryID, item.PageID, item.StaticKey = strings.TrimSpace(form.URL), form.CategoryID, form.PageID, form.StaticKey
	if form.SortOrder != nil {
		item.SortOrder = *form.SortOrder
	}
	if form.Enabled != nil {
		item.Enabled = *form.Enabled
	}
	if form.OpenInNewTab != nil {
		item.OpenInNewTab = *form.OpenInNewTab
	}
	if form.ParentID.Present {
		item.ParentID = form.ParentID.Value
	}
	if form.ChildrenMode != nil {
		item.ChildrenMode = *form.ChildrenMode
	}
	if item.ChildrenMode == "" {
		item.ChildrenMode = "manual"
	}
	switch item.Kind {
	case "category":
		if item.CategoryID == nil {
			return navigationInvalid("category_id", lang.Text("navigation.category_required"))
		}
	case "page":
		if item.PageID == nil {
			return navigationInvalid("page_id", lang.Text("navigation.page_required"))
		}
	case "static":
		if models.StaticNavigationURL(item.StaticKey) == "" {
			return navigationInvalid("static_key", lang.Text("navigation.static_required"))
		}
	case "link":
		if !models.ValidNavigationURL(item.URL) {
			return navigationInvalid("url", lang.Text("navigation.url_invalid"))
		}
	default:
		return navigationInvalid("kind", lang.Text("navigation.kind_invalid"))
	}
	if item.Kind != "category" && item.CategoryID != nil {
		return navigationInvalid("category_id", lang.Text("navigation.category_only"))
	}
	if item.Kind != "page" && item.PageID != nil {
		return navigationInvalid("page_id", lang.Text("navigation.page_only"))
	}
	if item.Kind != "static" && item.StaticKey != "" {
		return navigationInvalid("static_key", lang.Text("navigation.static_only"))
	}
	if item.Kind != "link" && item.URL != "" {
		return navigationInvalid("url", lang.Text("navigation.generated_url"))
	}
	return nil
}

func loadNavigationTarget(ctx context.Context, item *models.NavigationItem) error {
	item.Category, item.Page = nil, nil
	if item.Kind == "category" {
		category, err := model.Query[models.Category]().SharedLock().Find(ctx, *item.CategoryID)
		if db.IsNotFound(err) {
			return navigationInvalid("category_id", lang.Text("navigation.category_missing"))
		}
		if err != nil {
			return err
		}
		item.Category = &category
	}
	if item.Kind == "page" {
		page, err := db.Table("pages").Select("id", "slug", "status").WhereEq("id", *item.PageID).SharedLock().First[models.Page](ctx)
		if db.IsNotFound(err) {
			return navigationInvalid("page_id", lang.Text("navigation.page_missing"))
		}
		if err != nil {
			return err
		}
		item.Page = &page
	}
	return nil
}

func checkNavigationParent(ctx context.Context, item *models.NavigationItem) error {
	if item.ParentID == nil {
		return nil
	}
	if *item.ParentID == item.ID {
		return navigationInvalid("parent_id", lang.Text("navigation.parent_self"))
	}
	parent, err := model.Query[models.NavigationItem]().Find(ctx, *item.ParentID)
	if db.IsNotFound(err) {
		return navigationInvalid("parent_id", lang.Text("navigation.parent_missing"))
	}
	if err != nil {
		return err
	}
	if parent.ParentID != nil {
		return navigationInvalid("parent_id", lang.Text("navigation.max_depth"))
	}
	if parent.Position != item.Position {
		return navigationInvalid("parent_id", lang.Text("navigation.parent_position"))
	}
	if parent.ChildrenMode != "manual" {
		return navigationInvalid("parent_id", lang.Text("navigation.parent_manual"))
	}
	if item.ChildrenMode == "categories" {
		return navigationInvalid("children_mode", lang.Text("navigation.child_categories"))
	}
	return nil
}

func lockNavigationMenus(ctx context.Context) ([]models.NavigationMenu, error) {
	menus, err := model.Query[models.NavigationMenu]().OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(menus) != 2 {
		return nil, web.Errorf(409, "%s", lang.Text("navigation.not_initialized"))
	}
	return menus, nil
}

func advanceNavigationMenus(ctx context.Context, menus []models.NavigationMenu, positions ...string) error {
	changed := map[string]bool{}
	for _, position := range positions {
		changed[position] = true
	}
	for _, menu := range menus {
		if !changed[menu.Position] {
			continue
		}
		menu.Version++
		if err := model.Save(ctx, &menu); err != nil {
			return err
		}
	}
	return nil
}

func navigationInvalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func checkNavigationCapacity(ctx context.Context, item *models.NavigationItem, incomingChildren int) error {
	query := model.Query[models.NavigationItem]().WhereEq("position", item.Position).WhereNe("id", item.ID)
	total, err := query.Count(ctx)
	if err != nil {
		return err
	}
	if total+1+incomingChildren > 200 {
		return navigationInvalid("position", lang.Text("navigation.position_capacity"))
	}
	if item.ParentID == nil {
		roots, err := query.WhereNull("parent_id").Count(ctx)
		if err != nil {
			return err
		}
		if roots >= 50 {
			return navigationInvalid("position", lang.Text("navigation.position_roots"))
		}
	} else {
		children, err := query.WhereEq("parent_id", *item.ParentID).Count(ctx)
		if err != nil {
			return err
		}
		if children >= 50 {
			return navigationInvalid("parent_id", lang.Text("navigation.max_children"))
		}
	}
	return nil
}
