package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/authorposts"
	"app/lang"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	counts, err := db.Table("posts").Select("status").SelectRaw("COUNT(*) AS total").GroupBy("status").Get[authorposts.StatusCount](r)
	if err != nil {
		return web.Fail(err)
	}
	stats := map[string]int64{"all": 0, "published": 0, "draft": 0}
	for _, count := range counts {
		stats[count.Status] = count.Total
		stats["all"] += count.Total
	}
	for _, table := range []string{"categories", "users", "navigation_items"} {
		total, err := db.Table(table).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats[table] = int64(total)
	}
	for _, status := range []string{models.CommentPending, models.CommentApproved, models.CommentRejected} {
		count, err := model.Query[models.Comment]().WhereEq("status", status).WhereNull("removed_at").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats["comments_"+status] = int64(count)
	}
	recent, err := model.Query[models.Post]().Latest("updated_at").OrderByDesc("id").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range recent {
		recent[i].Body = ""
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.dashboard")})
	return inertia.Render("Admin/Dashboard", inertia.Props{"stats": stats, "recent": recent})
}
