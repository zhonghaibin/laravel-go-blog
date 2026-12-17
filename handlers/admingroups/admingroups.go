package admingroups

import (
	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Enabled         *bool    `json:"enabled"`
	Permissions     []string `json:"permissions"`
	Version         int64    `json:"version"`
	CurrentPassword string   `json:"current_password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message(lang.Text("validation.required")), rule.Max(80).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.name")),
		rule.Field(&f.Description, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.description")),
		rule.Field(&f.Enabled, rule.Required.Message(lang.Text("validation.required"))).Label(lang.Text("access.enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Permissions, rule.Max(50).Message(lang.Text("access.permissions_invalid"))).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Min(0).Message(lang.Text("validation.min.numeric"))),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")),
	)
}

type DeleteInput struct {
	Version         int64  `json:"version"`
	CurrentPassword string `json:"current_password"`
}

func (f *DeleteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")),
	)
}
func Index(r *web.Request) *web.Response {
	groups, err := model.Query[models.AdminGroup]().OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(groups.Items()))
	for _, group := range groups.Items() {
		ids = append(ids, group.ID)
	}
	permissions := map[int64][]string{}
	members := map[int64]int64{}
	own := map[int64]bool{}
	if len(ids) > 0 {
		rows, err := db.Table("admin_group_permissions").WhereIn("group_id", ids).OrderBy("permission").Get[struct {
			GroupID    int64
			Permission string
		}](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			permissions[row.GroupID] = append(permissions[row.GroupID], row.Permission)
		}
		counts, err := db.Table("admin_group_users").WhereIn("group_id", ids).Select("group_id").SelectRaw("COUNT(*) AS total").GroupBy("group_id").Get[struct {
			GroupID int64
			Total   int64
		}](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, count := range counts {
			members[count.GroupID] = count.Total
		}
		rowsOwn, err := db.Table("admin_group_users").WhereEq("user_id", models.CurrentUser(r).ID).Get[struct{ GroupID int64 }](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rowsOwn {
			own[row.GroupID] = true
		}
	}
	result := groups.Map(func(group models.AdminGroup) map[string]any {
		codes := permissions[group.ID]
		if codes == nil {
			codes = []string{}
		}
		return map[string]any{"id": group.ID, "name": group.Name, "description": group.Description, "enabled": group.Enabled, "version": group.Version, "permissions": codes, "members_count": members[group.ID], "can_edit": models.CurrentUser(r).IsAdmin || !own[group.ID]}
	})
	props := inertia.Props{"groups": result, "permissions": models.AdminPermissions()}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("access.title")})
	return inertia.Render("Admin/Groups", props)
}
func Store(r *web.Request) *web.Response { return save(r, 0) }
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}
func save(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if id != 0 && form.Version < 1 {
		return web.Invalid("version", lang.Text("access.stale"))
	}
	err = actions.SaveAdminGroup(r, id, actions.AdminGroupInput{CurrentPassword: form.CurrentPassword, Name: form.Name, Description: form.Description, Enabled: *form.Enabled, Permissions: form.Permissions, Version: form.Version})
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", lang.Text("access.name_taken"))
	}
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	return web.Redirect("/admin/groups").With("status", lang.Text("access.saved"))
}
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteAdminGroup(r, id, form.Version, form.CurrentPassword); err != nil {
		return adminaccess.Failure(r, err)
	}
	return web.Redirect("/admin/groups").With("status", lang.Text("access.deleted"))
}
