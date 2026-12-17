package migrations

import (
	"context"

	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

func addPostCategoryID(ctx context.Context) error {
	if err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.ForeignID("category_id").Nullable().Constrained().RestrictOnDelete()
		table.Index("category_id", "status")
	}); err != nil {
		return err
	}
	categories, err := model.Query[models.Category]().Get(ctx)
	if err != nil {
		return err
	}
	for _, category := range categories {
		if _, err := db.Table("posts").WhereEq("category", category.Name).Update(ctx, db.Values{"category_id": category.ID}); err != nil {
			return err
		}
	}
	return nil
}
