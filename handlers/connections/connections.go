package connections

import (
	"net/url"

	"app/lang"
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Filters struct {
	Tab    string `json:"tab"`
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	failed, err := validation.Validate(r, &filters,
		rule.Field(&filters.Tab, rule.In("following", "followers", "blocked").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.tab")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex("\x00").Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	if filters.Tab == "" {
		filters.Tab = "following"
	}
	actor := models.CurrentUser(r)
	related := db.Table("user_follows").Select("followed_id").WhereEq("follower_id", actor.ID)
	if filters.Tab == "followers" {
		related = db.Table("user_follows").Select("follower_id").WhereEq("followed_id", actor.ID)
	}
	if filters.Tab == "blocked" {
		related = db.Table("user_blocks").Select("blocked_id").WhereEq("blocker_id", actor.ID)
	}
	query := model.Query[models.User]().WhereIn("id", related)
	if filters.Search != "" {
		query = query.WhereLike("name", "%"+filters.Search+"%", false)
	}
	members, err := query.OrderByDesc("id").Paginate(r.WithContext(db.Writer(r)), r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	states, err := models.MemberRelationships(r, actor, members.Items())
	if err != nil {
		return web.Fail(err)
	}
	counts, err := models.CountConnections(r, actor.ID)
	if err != nil {
		return web.Fail(err)
	}
	page := members.Appends(url.Values{"tab": {filters.Tab}, "search": {filters.Search}}).Map(func(user models.User) models.ConnectedMember {
		return models.ConnectedMember{ID: user.ID, Name: user.Name, AvatarURL: user.AvatarURL, Bio: user.Bio, Relationship: states[user.ID]}
	})
	props := inertia.Props{"members": page, "filters": filters, "counts": counts}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.connections")})
	return inertia.Render("Account/Connections", props)
}
