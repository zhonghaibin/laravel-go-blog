package categories

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Filters struct {
	All bool `json:"all"`
}

type Input struct {
	Name        string                        `json:"name"`
	Description validation.Sometimes[*string] `json:"description"`
	SortOrder   *int                          `json:"sort_order"`
	IsVisible   *bool                         `json:"is_visible"`
	Version     int64                         `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IsVisible).Label(lang.Text("attributes.is_visible")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Name, rule.Required.Message(lang.Text("validation.required")), rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Description, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
	)
}

type UpdateInput Input

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IsVisible).Label(lang.Text("attributes.is_visible")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Name, rule.Required.Message(lang.Text("validation.required")), rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Description, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

type DeleteInput struct {
	Version int64 `json:"version"`
}

func (f *DeleteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	query := model.Query[models.Category]()
	if filters.All || adminaccess.IsRequest(r) {
		if err := auth.Authorize(r, models.AdminPermissionRequired("categories.view")); err != nil {
			return adminaccess.Failure(r, err)
		}
	} else {
		query = query.WhereEq("is_visible", true)
	}
	categories, err := query.OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	countQuery := db.Table("posts")
	if !filters.All && !adminaccess.IsRequest(r) {
		countQuery = countQuery.WhereEq("status", models.PostPublished)
	}
	counts, err := countQuery.Select("category_id").WhereNotNull("category_id").SelectRaw("COUNT(*) AS total").GroupBy("category_id").Get[struct {
		CategoryID int64
		Total      int64
	}](r)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	totals := make(map[int64]int64, len(counts))
	for _, count := range counts {
		totals[count.CategoryID] = count.Total
	}
	for i := range categories {
		categories[i].PostsCount = totals[categories[i].ID]
	}
	if adminaccess.IsRequest(r) && !r.ExpectsJSON() {
		head.Merge(r, head.Head{Title: lang.Text("titles.categories")})
		return inertia.Render("Admin/Categories", inertia.Props{"categories": categories})
	}
	return web.JSON(map[string]any{"data": categories}).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, follow")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	category := models.Category{IsVisible: true, Version: 1}
	if err := fill(&category, form); err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := model.Create(r, &category); err != nil {
		return writeFailure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/categories").With("status", lang.Text("categories.created"))
	}
	return web.Created(category)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateInput]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	category, err := db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (models.Category, error) {
		category, err := model.Query[models.Category]().LockForUpdate().FromRoute(r.WithContext(ctx), "category")
		if err != nil {
			return models.Category{}, err
		}
		if category.Version != form.Version {
			return models.Category{}, web.Errorf(http.StatusConflict, "%s", lang.Text("categories.stale"))
		}
		oldName := category.Name
		if err := fill(&category, Input(form)); err != nil {
			return models.Category{}, err
		}
		category.Version++
		if err := model.Save(ctx, &category); err != nil {
			return models.Category{}, err
		}
		if category.Name != oldName {
			_, err := db.Table("posts").WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereEq("category_id", category.ID).OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereNull("category_id").WhereEq("category", oldName) })
			}).Update(ctx, db.Values{"category": category.Name, "category_id": category.ID, "version": db.Raw("version + 1"), "updated_at": date.Now(ctx)})
			if err != nil {
				return models.Category{}, err
			}
		}
		return category, nil
	})
	if err != nil {
		return writeFailure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/categories").With("status", lang.Text("categories.updated"))
	}
	return web.JSON(category)
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		category, err := model.Query[models.Category]().LockForUpdate().FromRoute(r.WithContext(ctx), "category")
		if err != nil {
			return err
		}
		if category.Version != form.Version {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("categories.stale"))
		}
		if category.IsDefault {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("categories.default_delete"))
		}
		used, err := model.Query[models.Post]().WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("category_id", category.ID).OrWhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.WhereNull("category_id").WhereEq("category", category.Name)
			})
		}).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("categories.has_posts"))
		}
		used, err = model.Query[models.NavigationItem]().WhereEq("category_id", category.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("categories.in_navigation"))
		}
		return model.Delete(ctx, &category)
	})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/admin/categories").With("status", lang.Text("categories.deleted"))
	}
	return web.NoContent()
}

func fill(category *models.Category, form Input) error {
	category.Name = strings.TrimSpace(form.Name)
	category.NameKey = models.CategoryKey(category.Name)
	if category.NameKey == "" {
		return &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{lang.Text("categories.name_required")}}}}
	}
	if form.Description.Present {
		category.Description = ""
		if form.Description.Value != nil {
			category.Description = strings.TrimSpace(*form.Description.Value)
		}
	}
	if form.SortOrder != nil {
		category.SortOrder = *form.SortOrder
	}
	if form.IsVisible != nil {
		category.IsVisible = *form.IsVisible
	}
	if category.IsDefault && !category.IsVisible {
		return &web.InputError{Fields: validation.Errors{{Field: "is_visible", Messages: []string{lang.Text("categories.default_hide")}}}}
	}
	return nil
}

func writeFailure(r *web.Request, err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", lang.Text("categories.name_taken"))
	}
	return adminaccess.Failure(r, err)
}
