package navigation

import (
	"testing"

	"app/actions"
	"app/models"
)

func TestNavigationRejectsUnsafeAndAmbiguousLinks(t *testing.T) {
	for _, raw := range []string{"", "javascript:alert(1)", "data:text/html,x", "//evil.example", "///evil.example", "/\\evil.example", "/%2fexample.com", "/%5cevil.example", "/%0a/evil.example", "https://user:secret@example.com", "https://", "ftp://example.com", "about", "/bad%", "/bad\npath"} {
		if models.ValidNavigationURL(raw) {
			t.Errorf("accepted unsafe URL %q", raw)
		}
	}
	for _, raw := range []string{"/", "/posts?category=技术", "/about#team", "https://example.com/page?x=1&y=2", "http://localhost:8000/"} {
		if !models.ValidNavigationURL(raw) {
			t.Errorf("rejected valid URL %q", raw)
		}
	}
}

func TestNavigationInputPreservesFalseAndRejectsMixedTargets(t *testing.T) {
	item := models.NavigationItem{Enabled: true, OpenInNewTab: true}
	disabled, order := false, 0
	input := Input{Label: " 首页 ", Kind: "link", URL: "/", Position: "header", Enabled: &disabled, OpenInNewTab: &disabled, SortOrder: &order}
	if err := actions.FillNavigationItem(&item, actions.NavigationInput(input)); err != nil {
		t.Fatal(err)
	}
	if item.Enabled || item.OpenInNewTab || item.SortOrder != 0 || item.Label != "首页" {
		t.Fatalf("unexpected item: %#v", item)
	}
	id := int64(3)
	input.CategoryID = &id
	if actions.FillNavigationItem(&item, actions.NavigationInput(input)) == nil {
		t.Fatal("accepted both a link and a category")
	}
	input.Kind = "category"
	if actions.FillNavigationItem(&item, actions.NavigationInput(input)) == nil {
		t.Fatal("accepted a URL for a category navigation")
	}
	input.URL = ""
	if err := actions.FillNavigationItem(&item, actions.NavigationInput(input)); err != nil {
		t.Fatal(err)
	}
	input.CategoryID = nil
	if actions.FillNavigationItem(&item, actions.NavigationInput(input)) == nil {
		t.Fatal("accepted a category navigation without a category")
	}
}
