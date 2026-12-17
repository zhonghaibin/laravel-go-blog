package models

import (
	"testing"
)

func TestAdminAccessistrationRequiresAdminRole(t *testing.T) {
	if ManageSite()(t.Context(), &User{ID: 4}) == nil {
		t.Fatal("ordinary user can manage the site")
	}
	if err := ManageSite()(t.Context(), &User{ID: 4, IsAdmin: true}); err != nil {
		t.Fatal(err)
	}
}

func TestNavigationCategoryAddressTracksCurrentName(t *testing.T) {
	category := Category{ID: 9, Name: "技术 & 生活"}
	item := NavigationItem{Kind: "category", Category: &category, CategoryID: &category.ID, OpenInNewTab: true}
	display := item.ForDisplay()
	if display.Href != "/?category=%E6%8A%80%E6%9C%AF+%26+%E7%94%9F%E6%B4%BB" || display.Rel != "noopener noreferrer" {
		t.Fatalf("unexpected display: %#v", display)
	}
	category.Name = "新分类"
	if item.ForDisplay().Href == display.Href {
		t.Fatal("category URL remained stale after rename")
	}
}
