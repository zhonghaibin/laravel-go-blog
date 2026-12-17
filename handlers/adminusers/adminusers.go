package adminusers

import (
	"context"
	"net/http"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Filters struct {
	Search string `json:"search"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
	)
}

type Input struct {
	IsAdmin         *bool                         `json:"is_admin"`
	GroupIDs        validation.Sometimes[[]int64] `json:"group_ids"`
	Version         int64                         `json:"version"`
	CurrentPassword string                        `json:"current_password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GroupIDs, rule.Max(50).Message(lang.Text("access.groups_invalid"))).Invalid(lang.Text("access.groups_invalid")),
		rule.Field(&f.IsAdmin).Label(lang.Text("attributes.is_admin")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.User]()
	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", "%"+filters.Search+"%", false).OrWhereLike("email", "%"+filters.Search+"%", false)
		})
	}
	users, err := query.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	users = users.Appends(url.Values{"search": {filters.Search}})
	head.Merge(r, head.Head{Title: lang.Text("titles.users")})
	groups, err := model.Query[models.AdminGroup]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	memberships := map[int64][]int64{}
	ids := make([]int64, 0, len(users.Items()))
	for _, user := range users.Items() {
		ids = append(ids, user.ID)
	}
	if len(ids) > 0 {
		rows, err := db.Table("admin_group_users").WhereIn("user_id", ids).Get[struct {
			UserID  int64
			GroupID int64
		}](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			memberships[row.UserID] = append(memberships[row.UserID], row.GroupID)
		}
	}
	return inertia.Render("Admin/Users", inertia.Props{"users": users, "search": filters.Search, "groups": groups, "memberships": memberships})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		actor, err := actions.LockAdminAuthority(ctx, form.CurrentPassword)
		if err != nil {
			return err
		}
		user, err := model.Query[models.User]().LockForUpdate().FromRoute(r.WithContext(ctx), "user")
		if err != nil {
			return err
		}
		if actor.ID == user.ID {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("admin.cannot_change_self"))
		}
		if user.AdminVersion != form.Version {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("admin.user_stale"))
		}
		if !actor.IsAdmin && (user.IsAdmin || (form.IsAdmin != nil && *form.IsAdmin != user.IsAdmin)) {
			return web.Errorf(403, "%s", lang.Text("access.super_admin_only"))
		}
		if form.IsAdmin == nil && !form.GroupIDs.Present {
			return &web.InputError{Fields: validation.Errors{{Field: "group_ids", Messages: []string{lang.Text("access.groups_invalid")}}}}
		}
		if form.GroupIDs.Present {
			if err := actions.AssignAdminGroups(ctx, user.ID, form.GroupIDs.Value); err != nil {
				return err
			}
		}
		values := db.Values{"admin_version": user.AdminVersion + 1}
		if form.IsAdmin != nil {
			values["is_admin"] = *form.IsAdmin
		}
		return model.Update(ctx, &user, values)
	})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	return web.Redirect("/admin/users").With("status", lang.Text("admin.permissions_updated"))
}
