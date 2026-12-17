package categories

import (
	"testing"

	"app/models"
	"go.laravel.com/validation"
)

func TestCategoryInputNormalizesNamesAndPreservesOmittedFields(t *testing.T) {
	category := models.Category{Description: "旧描述", SortOrder: 5, IsVisible: true}
	input := Input{Name: " Go 技术 "}
	if err := fill(&category, input); err != nil {
		t.Fatal(err)
	}
	if category.Name != "Go 技术" || category.NameKey != "go 技术" || category.Description != "旧描述" || category.SortOrder != 5 || !category.IsVisible {
		t.Fatalf("unexpected category: %#v", category)
	}
	hidden, order := false, 0
	input.Description = validation.Sometimes[*string]{Present: true}
	input.IsVisible, input.SortOrder = &hidden, &order
	if err := fill(&category, input); err != nil {
		t.Fatal(err)
	}
	if category.Description != "" || category.SortOrder != 0 || category.IsVisible {
		t.Fatalf("clearing failed: %#v", category)
	}
	category.IsDefault = true
	if fill(&category, input) == nil {
		t.Fatal("default category could be hidden")
	}
	if fill(&category, Input{Name: "  "}) == nil {
		t.Fatal("accepted blank category name")
	}
}
