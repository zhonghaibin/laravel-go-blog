package models_test

import (
	"testing"

	"app/models"
)

func TestNavigationTreePreservesOrderAndHidesOrphans(t *testing.T) {
	rootID := int64(10)
	items := []models.NavigationItem{
		{ID: 31, Label: "child-late", Kind: "link", URL: "/late", Position: "header", ParentID: &rootID, SortOrder: 2},
		{ID: 12, Label: "second-root", Kind: "static", StaticKey: "home", Position: "header", SortOrder: 1},
		{ID: rootID, Label: "first-root", Kind: "static", StaticKey: "posts", Position: "header"},
		{ID: 30, Label: "child-first", Kind: "link", URL: "/first", Position: "header", ParentID: &rootID, SortOrder: 1, OpenInNewTab: true},
		{ID: 32, Label: "wrong-position", Kind: "link", URL: "/wrong", Position: "footer", ParentID: &rootID},
		{ID: 33, Label: "orphan", Kind: "link", URL: "/orphan", Position: "header", ParentID: new(int64(99))},
	}
	tree := models.NavigationTree(items)
	if len(tree) != 2 || tree[0].ID != rootID || tree[1].ID != 12 {
		t.Fatalf("wrong roots: %#v", tree)
	}
	children := tree[0].Children
	if len(children) != 2 || children[0].ID != 30 || children[1].ID != 31 {
		t.Fatalf("wrong children: %#v", children)
	}
	if children[0].Href != "/first" || children[0].Rel != "noopener noreferrer" || tree[1].Href != "/" {
		t.Fatal("display URLs or safe link attributes lost")
	}
	if items[0].Children != nil {
		t.Fatal("tree construction changed input")
	}
}

func TestNavigationTargetsGenerateServerOwnedURLs(t *testing.T) {
	page := models.Page{Slug: "about"}
	item := (models.NavigationItem{Kind: "page", Page: &page}).ForDisplay()
	if item.Href != "/pages/about" {
		t.Fatal(item.Href)
	}
	item = (models.NavigationItem{Kind: "static", StaticKey: "missing", URL: "https://evil.example"}).ForDisplay()
	if item.Href != "" {
		t.Fatal("unknown fixed link fell back to supplied URL")
	}
	item = (models.NavigationItem{Kind: "link", URL: "javascript:alert(1)"}).ForDisplay()
	if item.Href != "" {
		t.Fatal("unsafe stored URL exposed")
	}
	for _, option := range models.StaticNavigationOptions() {
		if !models.ValidNavigationURL(option.URL) {
			t.Fatalf("unsafe fixed URL: %s", option.URL)
		}
	}
}
