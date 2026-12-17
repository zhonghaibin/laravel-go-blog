package members

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	posts, err := model.Query[models.Post]().WhereEq("user_id", user.ID).WhereEq("status", models.PostPublished).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	published := db.Table("posts").Select("id").WhereEq("status", models.PostPublished)
	comments, err := models.PublicComments().WhereEq("user_id", user.ID).WhereNull("removed_at").WhereIn("post_id", published).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := models.CountConnections(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	states, err := models.MemberRelationships(r, models.CurrentUser(r), []models.User{user})
	if err != nil {
		return web.Fail(err)
	}
	data := inertia.Props{"relationship": states[user.ID], "member": map[string]any{
		"id": user.ID, "name": user.Name, "bio": user.Bio, "avatar_url": user.AvatarURL,
		"website": user.Website, "joined_at": user.CreatedAt,
	}, "stats": map[string]any{"posts": posts, "comments": comments, "following": counts.Following, "followers": counts.Followers}}
	if r.ExpectsJSON() {
		return web.JSON(data)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.member_home", user.Name)})
	return inertia.Render("Members/Show", data)
}
