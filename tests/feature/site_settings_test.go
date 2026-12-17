package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
)

func TestSiteSettingsAuthorizationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	normal := client.ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 42, Name: "作者"})
	for _, path := range []string{"/admin/categories", "/admin/navigation"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		client.PutJSON(path+"/123", map[string]any{}).AssertUnauthorized()
		client.DeleteJSON(path+"/123", map[string]any{}).AssertUnauthorized()
		normal.PostJSON(path, map[string]any{}).AssertForbidden()
		normal.PutJSON(path+"/123", map[string]any{}).AssertForbidden()
		normal.DeleteJSON(path+"/123", map[string]any{}).AssertForbidden()
	}
	normal.GetJSON("/categories?all=true").AssertForbidden()
	normal.GetJSON("/navigation?all=true").AssertForbidden()
}

func TestSiteSettingsRejectInvalidInputsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t).ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 42, Name: "管理员", IsAdmin: true})
	client.PostJSON("/admin/categories", map[string]any{"name": ""}).AssertUnprocessable().AssertInvalid("name")
	client.PostJSON("/admin/categories", map[string]any{"name": strings.Repeat("字", 51)}).AssertUnprocessable().AssertInvalid("name")
	client.PostJSON("/admin/categories", map[string]any{"name": "技术", "sort_order": -1}).AssertUnprocessable().AssertInvalid("sort_order")
	client.PutJSON("/admin/categories/123", map[string]any{"name": "技术"}).AssertUnprocessable().AssertInvalid("version")
	client.DeleteJSON("/admin/categories/123").AssertUnprocessable().AssertInvalid("version")
	client.PostJSON("/admin/navigation", map[string]any{"label": "危险链接", "kind": "link", "url": "javascript:alert(1)", "position": "header"}).AssertUnprocessable().AssertInvalid("url")
	client.PostJSON("/admin/navigation", map[string]any{"label": "分类", "kind": "category", "position": "header"}).AssertUnprocessable().AssertInvalid("category_id")
	client.PostJSON("/admin/navigation", map[string]any{"label": "首页", "kind": "link", "url": "/", "position": "bad"}).AssertUnprocessable().AssertInvalid("position")
	client.PutJSON("/admin/navigation/123", map[string]any{"label": "首页", "kind": "link", "url": "/", "position": "header"}).AssertUnprocessable().AssertInvalid("version")
	client.DeleteJSON("/admin/navigation/123").AssertUnprocessable().AssertInvalid("version")
}

func TestSiteCategoriesRenameArticlesAndProtectReferences(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	category := admin.PostJSON("/admin/categories", map[string]any{"name": " Go ", "description": "技术文章", "sort_order": 10}).AssertCreated().AssertJSONPath("name", "Go").JSON[models.Category]()
	admin.PostJSON("/admin/categories", map[string]any{"name": "go"}).AssertUnprocessable().AssertInvalid("name")
	categoryPath := fmt.Sprintf("/admin/categories/%d", category.ID)
	post := admin.PostJSON("/posts", map[string]any{"title": "文章", "body": "正文", "category_id": category.ID}).AssertCreated().AssertJSONPath("category", "Go").JSON[models.Post]()
	admin.DeleteJSON(categoryPath, map[string]any{"version": category.Version}).AssertConflict()
	item := admin.PostJSON("/admin/navigation", map[string]any{"label": "技术", "kind": "category", "category_id": category.ID, "position": "header"}).AssertCreated().JSON[models.NavigationItem]()
	admin.PutJSON(categoryPath, map[string]any{"name": "新分类", "version": category.Version}).AssertOK().AssertJSONPath("version", category.Version+1)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "category": "新分类", "version": post.Version + 1})
	client.GetJSON("/posts?category=新分类").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON("/navigation").AssertOK().AssertSee("新分类")
	admin.PutJSON(fmt.Sprintf("/posts/%d", post.ID), map[string]any{"title": post.Title, "body": post.Body, "version": post.Version, "category": "Go"}).AssertConflict()
	admin.PutJSON(categoryPath, map[string]any{"name": "覆盖", "version": category.Version}).AssertConflict()
	admin.DeleteJSON(fmt.Sprintf("/posts/%d", post.ID), map[string]any{"version": post.Version + 1}).AssertNoContent()
	admin.DeleteJSON(categoryPath, map[string]any{"version": category.Version + 1}).AssertConflict()
	admin.DeleteJSON(fmt.Sprintf("/admin/navigation/%d", item.ID), map[string]any{"version": item.Version}).AssertNoContent()
	admin.DeleteJSON(categoryPath, map[string]any{"version": category.Version + 1}).AssertNoContent()
}

func TestSiteNavigationVisibilityOrderingAndVersionChecks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	item := admin.PostJSON("/admin/navigation", map[string]any{"label": "关于", "kind": "link", "url": "/about", "position": "header", "sort_order": 0, "enabled": false, "open_in_new_tab": true}).AssertCreated().AssertJSONPath("enabled", false).AssertJSONPath("rel", "noopener noreferrer").JSON[models.NavigationItem]()
	path := fmt.Sprintf("/admin/navigation/%d", item.ID)
	client.GetJSON("/navigation").AssertOK().AssertDontSee("关于")
	admin.GetJSON("/navigation?all=true").AssertOK().AssertSee("关于")
	admin.PutJSON(path, map[string]any{"label": "关于", "kind": "link", "url": "/about", "position": "header", "sort_order": 1, "enabled": true, "open_in_new_tab": false, "version": item.Version}).AssertOK().AssertJSONPath("enabled", true).AssertJSONPath("open_in_new_tab", false).AssertJSONPath("version", item.Version+1)
	client.GetJSON("/navigation").AssertOK().AssertSee("关于")
	admin.DeleteJSON(path, map[string]any{"version": item.Version}).AssertConflict()
	admin.DeleteJSON(path, map[string]any{"version": item.Version + 1}).AssertNoContent()
}

func TestAdminAccessCommandGrantsAndRevokesExistingAccounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Command(fmt.Sprintf("admin:access %d", user.ID)).AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": true})
	client.Command(fmt.Sprintf("admin:access --revoke %d", user.ID)).AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false})
}

func TestSiteCategoryVisibilityAndAuthorAssignments(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	writer := client.Create(factories.User)
	admin, author := client.ActingAs(&adminUser), client.ActingAs(&writer)
	category := admin.PostJSON("/admin/categories", map[string]any{"name": "旅行", "is_visible": true}).AssertCreated().JSON[models.Category]()
	path := fmt.Sprintf("/admin/categories/%d", category.ID)
	client.GetJSON("/categories").AssertOK().AssertSee("旅行")
	post := author.PostJSON("/posts", map[string]any{"title": "游记", "body": "正文", "category_id": category.ID}).AssertCreated().JSON[models.Post]()
	admin.PutJSON(path, map[string]any{"name": category.Name, "version": category.Version, "is_visible": false}).AssertOK()
	client.GetJSON("/categories").AssertOK().AssertDontSee("旅行")
	admin.GetJSON("/categories?all=true").AssertOK().AssertSee("旅行")
	author.PutJSON(fmt.Sprintf("/posts/%d", post.ID), map[string]any{"title": "修改", "body": post.Body, "version": post.Version}).AssertOK().AssertJSONPath("category_id", category.ID)
	author.PostJSON("/posts", map[string]any{"title": "新文章", "body": "正文", "category_id": category.ID}).AssertUnprocessable().AssertInvalid("category")
	author.PostJSON("/posts", map[string]any{"title": "未知分类", "body": "正文", "category": "不存在的分类"}).AssertUnprocessable().AssertInvalid("category")
	client.AssertDatabaseCount("posts", 1)
	nav := admin.PostJSON("/admin/navigation", map[string]any{"label": "旅行导航", "kind": "category", "category_id": category.ID, "position": "header"}).AssertCreated().JSON[models.NavigationItem]()
	client.GetJSON("/navigation").AssertOK().AssertDontSee(nav.Label)
	admin.GetJSON("/navigation?all=true").AssertOK().AssertSee(nav.Label)
	admin.PutJSON(path, map[string]any{"name": category.Name, "version": category.Version + 1, "is_visible": true}).AssertOK()
	client.GetJSON("/navigation").AssertOK().AssertSee(nav.Label)
}
