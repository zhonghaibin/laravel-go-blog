package actions

import (
	"testing"

	"go.laravel.com/web"
)

func TestNavigationTreePreparationRejectsConflictingTargetsAndStructure(t *testing.T) {
	good := NavigationNode{Label: "首页", Kind: "static", StaticKey: "home"}
	for _, test := range []struct {
		nodes []NavigationNode
		field string
	}{
		{[]NavigationNode{{Label: "页面", Kind: "page"}}, "menus.0.page_id"},
		{[]NavigationNode{{ID: 7, Label: "首页", Kind: "static", StaticKey: "home"}, {ID: 7, Label: "重复", Kind: "static", StaticKey: "home"}}, "menus.1.id"},
		{[]NavigationNode{{Label: "一级", Kind: "static", StaticKey: "home", Children: []NavigationNode{{Label: "二级", Kind: "static", StaticKey: "home", Children: []NavigationNode{good}}}}}, "menus.0.children.0.children"},
		{[]NavigationNode{{Label: "自动分类", Kind: "static", StaticKey: "home", ChildrenMode: new("categories"), Children: []NavigationNode{good}}}, "menus.0.children"},
	} {
		_, err := prepareNavigationTree("header", test.nodes)
		input, ok := err.(*web.InputError)
		if !ok || len(input.Fields) != 1 || input.Fields[0].Field != test.field {
			t.Fatalf("expected %s, got %v", test.field, err)
		}
	}
	prepared, err := prepareNavigationTree("header", []NavigationNode{{Label: "主菜单", Kind: "static", StaticKey: "home", Children: []NavigationNode{good}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared) != 1 || len(prepared[0].children) != 1 || prepared[0].item.Position != "header" {
		t.Fatal("valid menu tree failed to normalize")
	}
	if prepared[0].item.SortOrder != 0 || prepared[0].children[0].item.SortOrder != 0 || !prepared[0].item.Enabled {
		t.Fatal("array ordering or enabled defaults lost")
	}
}
