package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestNavigationMenuAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	for _, path := range []string{"/admin/navigation-menus", "/admin/navigation-targets?kind=static", "/admin/navigation/123"} {
		client.Get(path).AssertRedirect("/admin/login")
		client.GetJSON(path).AssertUnauthorized()
		client.ActingAs(&models.User{ID: 42, EmailVerifiedAt: new(client.Now())}).GetJSON(path).AssertForbidden()
		client.ActingAs(&models.User{ID: 43, IsAdmin: true}).GetJSON(path).AssertForbidden()
	}
	client.PutJSON("/admin/navigation-menus/header", nil).AssertUnauthorized()
	client.ActingAs(&models.User{ID: 42, EmailVerifiedAt: new(client.Now())}).PutJSON("/admin/navigation-menus/header", nil).AssertForbidden()
	client.ActingAs(&models.User{ID: 43, IsAdmin: true}).PutJSON("/admin/navigation-menus/header", nil).AssertForbidden()
	admin := client.ActingAs(&models.User{ID: 44, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.GetJSON("/admin/navigation-targets?kind=static").AssertOK().AssertJSONPath("data.0.key", "home").AssertHeader("Cache-Control", "private, no-store")
	for _, test := range []struct{ field, value string }{
		{"kind", "product"}, {"search", strings.Repeat("x", 101)}, {"page", "0"}, {"page", "01"},
	} {
		query := url.Values{"kind": {"page"}, test.field: {test.value}}
		admin.GetJSON("/admin/navigation-targets?" + query.Encode()).AssertUnprocessable().AssertInvalid(test.field)
	}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"menus": []any{}}).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1}).AssertUnprocessable().AssertInvalid("menus")
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": nil}).AssertUnprocessable().AssertInvalid("menus")
	for i, test := range []struct {
		field string
		value any
	}{
		{"label", " "}, {"label", strings.Repeat("x", 51)}, {"kind", "product"},
		{"url", "javascript:alert(1)"}, {"page_id", 3}, {"static_key", "home"},
		{"children_mode", "invalid"}, {"category_id", 0},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			node := map[string]any{"label": "首页", "kind": "link", "url": "/"}
			node[test.field] = test.value
			admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{node}}).AssertUnprocessable().AssertInvalid("menus.0." + test.field)
		})
	}
	for _, test := range []struct {
		node  map[string]any
		field string
	}{
		{map[string]any{"label": "功能", "kind": "static", "static_key": "missing"}, "static_key"},
		{map[string]any{"label": "页面", "kind": "page"}, "page_id"},
		{map[string]any{"label": "分类", "kind": "category"}, "category_id"},
	} {
		admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{test.node}}).AssertUnprocessable().AssertInvalid("menus.0." + test.field)
	}
	leaf := map[string]any{"label": "三级", "kind": "link", "url": "/third"}
	child := map[string]any{"label": "子菜单", "kind": "link", "url": "/child", "children": []any{leaf}}
	root := map[string]any{"label": "主菜单", "kind": "link", "url": "/", "children": []any{child}}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{root}}).AssertUnprocessable().AssertInvalid("menus.0.children.0.children")
	root["children"], root["children_mode"] = []any{leaf}, "categories"
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{root}}).AssertUnprocessable().AssertInvalid("menus.0.children")
	root = map[string]any{"id": 3, "label": "首页", "kind": "link", "url": "/"}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{root, root}}).AssertUnprocessable().AssertInvalid("menus.1.id")
	admin.PutJSON("/admin/navigation-menus/invalid", map[string]any{"version": 1, "menus": []any{}}).AssertNotFound()
	for _, test := range []struct {
		input map[string]any
		field string
	}{
		{map[string]any{"label": "页面", "kind": "page", "position": "header"}, "page_id"},
		{map[string]any{"label": "固定链接", "kind": "static", "static_key": "missing", "position": "header"}, "static_key"},
		{map[string]any{"label": "首页", "kind": "link", "url": "/", "position": "header", "parent_id": 0}, "parent_id"},
	} {
		admin.PostJSON("/admin/navigation", test.input).AssertUnprocessable().AssertInvalid(test.field)
	}
}

func navigationMenu(t *testing.T, client *laraveltest.Client, position string) models.NavigationMenu {
	t.Helper()
	state := client.GetJSON("/admin/navigation-menus").AssertOK().JSON[struct {
		Menus []models.NavigationMenu `json:"menus"`
	}]()
	for _, menu := range state.Menus {
		if menu.Position == position {
			return menu
		}
	}
	t.Fatalf("missing menu %s", position)
	return models.NavigationMenu{}
}

func navigationNodes(items []models.NavigationItem) []actions.NavigationNode {
	nodes := []actions.NavigationNode{}
	for _, item := range items {
		nodes = append(nodes, actions.NavigationNode{ID: item.ID, Label: item.Label, Kind: item.Kind, URL: item.URL,
			CategoryID: item.CategoryID, PageID: item.PageID, StaticKey: item.StaticKey, Enabled: new(item.Enabled),
			OpenInNewTab: new(item.OpenInNewTab), ChildrenMode: new(item.ChildrenMode), Children: navigationNodes(item.Children)})
	}
	return nodes
}

func TestNavigationMenusSaveTreesAndRespectTargetVisibility(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&adminUser)
	category := client.Create(factories.Category, func(category *models.Category) {
		category.Name, category.NameKey = "导航公开分类", "导航公开分类"
	})
	hidden := client.Create(factories.Category, func(category *models.Category) {
		category.Name, category.NameKey, category.IsVisible = "导航隐藏分类", "导航隐藏分类", false
	})
	page := client.Create(factories.Page.For("user", adminUser), func(page *models.Page) {
		page.Title, page.Slug, page.Status, page.PublishedAt = "关于页面", "nav-about", models.PagePublished, new(client.Now())
	})
	menu := navigationMenu(t, admin, "header")
	nodes := []actions.NavigationNode{
		{Label: "主菜单", Kind: "static", StaticKey: "home", Children: []actions.NavigationNode{
			{Label: "分类子菜单", Kind: "category", CategoryID: &category.ID},
			{Label: "页面子菜单", Kind: "page", PageID: &page.ID, OpenInNewTab: new(true)},
		}},
		{Label: "自动分类菜单", Kind: "static", StaticKey: "posts", ChildrenMode: new("categories")},
	}
	menu = admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": nodes}).AssertOK().
		AssertJSONCount("items", 2).AssertJSONCount("items.0.children", 2).AssertJSONPath("items.1.sort_order", 1).
		AssertJSONPath("items.0.children.1.href", page.Path()).AssertJSONPath("items.0.children.1.rel", "noopener noreferrer").JSON[models.NavigationMenu]()
	client.AssertDatabaseHas("navigation_items", db.Values{"id": menu.Items[0].Children[1].ID, "parent_id": menu.Items[0].ID, "page_id": page.ID})
	public := client.GetJSON("/navigation").AssertOK().AssertSee("分类子菜单").AssertSee("页面子菜单").
		AssertSee(category.Name).AssertDontSee(hidden.Name).JSON[struct {
		Data []models.NavigationItem `json:"data"`
	}]()
	for _, root := range public.Data {
		if root.Label == "自动分类菜单" && len(root.Children) == 0 {
			t.Fatal("automatic category children missing")
		}
	}
	admin.GetJSON("/admin/navigation-targets?kind=page&search=关于页面").AssertOK().AssertJSONPath("data.0.id", page.ID).AssertJSONMissingPath("data.0.body")
	admin.DeleteJSON(fmt.Sprintf("/admin/pages/%d", page.ID), map[string]any{"version": page.Version}).AssertConflict()
	page = admin.PutJSON(fmt.Sprintf("/admin/pages/%d", page.ID), map[string]any{"title": page.Title, "slug": page.Slug, "body": page.Body, "status": models.PageDraft, "version": page.Version}).AssertOK().JSON[models.Page]()
	client.GetJSON("/navigation").AssertOK().AssertDontSee("页面子菜单").AssertSee("分类子菜单")
	menu = admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "enabled": false, "menus": navigationNodes(menu.Items)}).AssertOK().AssertJSONPath("enabled", false).JSON[models.NavigationMenu]()
	client.GetJSON("/navigation").AssertOK().AssertDontSee("主菜单").AssertDontSee("自动分类菜单").AssertSee("RSS")
	nodes = navigationNodes(menu.Items)
	nodes[0].Children = nodes[0].Children[:1]
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "enabled": true, "menus": nodes}).AssertOK().AssertJSONPath("items.0.id", menu.Items[0].ID)
	admin.DeleteJSON(fmt.Sprintf("/admin/pages/%d", page.ID), map[string]any{"version": page.Version}).AssertNoContent()
}

func TestNavigationMenuVersionsAndFailuresKeepChangesAtomic(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	menu := navigationMenu(t, admin, "header")
	menu = admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": []actions.NavigationNode{
		{Label: "原主菜单", Kind: "static", StaticKey: "home", Children: []actions.NavigationNode{{Label: "子菜单", Kind: "link", URL: "/child"}}},
	}}).AssertOK().JSON[models.NavigationMenu]()
	root, child := menu.Items[0], menu.Items[0].Children[0]
	admin.PostJSON("/admin/navigation", map[string]any{"label": "新增导航", "kind": "link", "url": "/new", "position": "header"}).AssertCreated()
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": []any{}}).AssertConflict()
	menu = navigationMenu(t, admin, "header")
	broken := navigationNodes(menu.Items)
	broken[0].Label = "应当回滚"
	broken = append(broken, actions.NavigationNode{Label: "不存在的页面", Kind: "page", PageID: new(int64(9223372036854775807))})
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": broken}).AssertUnprocessable().AssertInvalid("menus.2.page_id")
	client.AssertDatabaseHas("navigation_items", db.Values{"id": root.ID, "label": "原主菜单", "version": root.Version})
	client.AssertDatabaseHas("navigation_menus", db.Values{"position": "header", "version": menu.Version})
	footer := navigationMenu(t, admin, "footer")
	broken[2] = actions.NavigationNode{ID: footer.Items[0].ID, Label: "跨组菜单", Kind: "link", URL: "/"}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": broken}).AssertUnprocessable().AssertInvalid("menus.2.id")
	client.AssertDatabaseHas("navigation_items", db.Values{"id": root.ID, "label": "原主菜单", "version": root.Version})
	admin.DeleteJSON(fmt.Sprintf("/admin/navigation/%d", root.ID), map[string]any{"version": root.Version}).AssertConflict()
	admin.PutJSON(fmt.Sprintf("/admin/navigation/%d", child.ID), map[string]any{"label": child.Label, "kind": child.Kind, "url": child.URL, "position": "header", "version": child.Version, "parent_id": child.ID}).AssertUnprocessable().AssertInvalid("parent_id")
	admin.PutJSON(fmt.Sprintf("/admin/navigation/%d", root.ID), map[string]any{"label": root.Label, "kind": root.Kind, "static_key": root.StaticKey, "position": "footer", "version": root.Version}).AssertOK()
	client.AssertDatabaseHas("navigation_items", db.Values{"id": child.ID, "position": "footer", "parent_id": root.ID, "version": child.Version + 1})
	client.AssertDatabaseHas("navigation_menus", db.Values{"position": "header", "version": menu.Version + 1})
	client.AssertDatabaseHas("navigation_menus", db.Values{"position": "footer", "version": footer.Version + 1})
	admin.PutJSON(fmt.Sprintf("/admin/navigation/%d", child.ID), map[string]any{"label": child.Label, "kind": child.Kind, "url": child.URL, "position": "footer", "version": child.Version}).AssertConflict()
}

func TestNavigationMenusCanBeExplicitlyCleared(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	menu := navigationMenu(t, admin, "header")
	footer := navigationMenu(t, admin, "footer")
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": menu.Version, "menus": []any{}}).AssertOK().AssertJSONCount("items", 0)
	left, err := model.Query[models.NavigationItem]().WhereEq("position", "header").Count(client.Context())
	if err != nil || left != 0 {
		t.Fatalf("header not cleared: %d %v", left, err)
	}
	client.AssertDatabaseHas("navigation_items", db.Values{"id": footer.Items[0].ID})
	client.AssertDatabaseHas("navigation_menus", db.Values{"position": "footer", "version": footer.Version})
	client.GetJSON("/navigation").AssertOK().AssertSee("RSS")
}
