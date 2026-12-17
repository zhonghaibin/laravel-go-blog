package migrations

import (
	"context"
	"strings"

	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(50)
		table.String("name_key").Length(50).Unique()
		table.String("description").Length(300).Default("")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_visible").Default(false)
		table.Boolean("is_default").Default(false)
		table.BigInteger("version").Default(1)
		table.Timestamps()
		table.Index("is_visible", "sort_order", "id")
	}); err != nil {
		return err
	}
	fallback := models.Category{Name: "随笔", NameKey: "随笔", IsVisible: true, IsDefault: true, Version: 1}
	if err := model.Create(ctx, &fallback); err != nil {
		return err
	}
	legacy, err := db.Table("posts").Select("category").SelectRaw("MAX(CASE WHEN status = ? THEN 1 ELSE 0 END) AS visible", "published").GroupBy("category").OrderBy("category").Get[struct {
		Category string
		Visible  int
	}](ctx)
	if err != nil {
		return err
	}
	for _, old := range legacy {
		name := strings.TrimSpace(old.Category)
		if name == "" {
			name = fallback.Name
		}
		key := models.CategoryKey(name)
		category, err := model.Query[models.Category]().WhereEq("name_key", key).First(ctx)
		if db.IsNotFound(err) {
			category = models.Category{Name: name, NameKey: key, IsVisible: old.Visible > 0, Version: 1}
			err = model.Create(ctx, &category)
		}
		if err != nil {
			return err
		}
		if old.Visible > 0 && !category.IsVisible {
			category.IsVisible = true
			if err := model.Save(ctx, &category); err != nil {
				return err
			}
		}
		if category.Name != old.Category {
			if _, err := db.Table("posts").WhereEq("category", old.Category).Update(ctx, db.Values{"category": category.Name}); err != nil {
				return err
			}
		}
	}
	return nil
}
