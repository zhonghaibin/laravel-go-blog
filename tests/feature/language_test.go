package feature_test

import (
	"strings"
	"testing"

	"app/models"
)

func TestBackendLanguageMessagesWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.PostJSON("/login", map[string]any{}).AssertUnprocessable().
		AssertInvalidMessage("email", "请填写邮箱。").AssertInvalidMessage("password", "请填写密码。")
	client.PostJSON("/login", map[string]any{"email": "invalid", "password": strings.Repeat("a", 73)}).AssertUnprocessable().
		AssertInvalidMessage("email", "请输入有效的邮箱地址。").AssertInvalidMessage("password", "密码不能超过 72 字节。")
	client.GetJSON("/email/verify").AssertOK().
		AssertJSONPath("message", "请打开邮箱中的验证链接。链接有效期为 60 分钟，也可在个人中心申请重发。")
	admin := client.ActingAs(&models.User{ID: 44, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1}).AssertUnprocessable().
		AssertInvalidMessage("menus", "请明确提交完整菜单列表；清空菜单请提交空数组。")
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": -1, "menus": []any{}}).AssertUnprocessable().
		AssertInvalidMessage("version", "版本号不能小于 1。")
	node := map[string]any{"label": "首页", "kind": "link", "url": "/", "enabled": "invalid"}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{node}}).AssertUnprocessable().
		AssertInvalidMessage("menus.0.enabled", "启用开关的类型或格式不正确。")
	node["enabled"], node["label"] = true, strings.Repeat("字", 51)
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": []any{node}}).AssertUnprocessable().
		AssertInvalidMessage("menus.0.label", "菜单名称不能超过 50 个字。")
	list := make([]any, 51)
	for i := range list {
		list[i] = map[string]any{"label": "首页", "kind": "link", "url": "/"}
	}
	admin.PutJSON("/admin/navigation-menus/header", map[string]any{"version": 1, "menus": list}).AssertUnprocessable().
		AssertInvalidMessage("menus", "菜单列表不能超过 50 项。")
}
