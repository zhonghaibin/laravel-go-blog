package lang_test

import (
	"testing"

	"app/lang"
)

func TestLanguageCatalogFallbackAndFormatting(t *testing.T) {
	for _, locale := range []string{"zh_CN", "zh-CN", "ZH-cn", "", "missing", "../../other"} {
		if got := lang.Get(locale, "auth.verify_email"); got != "请先验证邮箱。" {
			t.Errorf("locale %q: %q", locale, got)
		}
	}
	if got := lang.Text("titles.member_home", "读者%测试"); got != "读者%测试的主页" {
		t.Fatal(got)
	}
	if got := lang.Text("admin.user_permissions_updated", int64(42)); got != "用户 42 的管理员权限已更新。" {
		t.Fatal(got)
	}
	if got := lang.Text("validation.max.string"); got != ":attribute不能超过 :max 个字。" {
		t.Fatalf("validation placeholders changed: %q", got)
	}
	if got := lang.Get("missing", "missing.message", "ignored"); got != "missing.message" {
		t.Fatalf("unknown key: %q", got)
	}
}
