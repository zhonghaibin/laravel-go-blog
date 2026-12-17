package authorposts

import (
	"net/url"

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
	Search   string `json:"search"`
	Status   string `json:"status"`
	Category string `json:"category"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Category, rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.category")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In(models.PostDraft, models.PostPublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
	)
}

type StatusCount struct {
	Status string `json:"status"`
	Total  int64  `json:"total"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	query := model.Query[models.Post]().With("user")
	if !adminaccess.IsRequest(r) {
		query = query.WhereEq("user_id", user.ID)
	}
	if filters.Category != "" {
		query = query.WhereEq("category", filters.Category)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Search != "" {
		query = query.WhereLike("title", "%"+filters.Search+"%", false)
	}
	posts, err := query.Latest("updated_at").OrderByDesc("id").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(posts.Items()))
	for _, post := range posts.Items() {
		ids = append(ids, post.ID)
	}
	totals, err := models.PublicCommentCounts(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	likes, err := models.PostLikeStates(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	posts = posts.Appends(url.Values{"search": {filters.Search}, "status": {filters.Status}, "category": {filters.Category}}).Map(func(post models.Post) models.Post {
		post = post.ForReading()
		post.CommentsCount = totals[post.ID]
		post.LikesCount, post.Liked = likes[post.ID].Count, likes[post.ID].Liked
		post.Body = ""
		return post
	})
	countQuery := db.Table("posts")
	if !adminaccess.IsRequest(r) {
		countQuery = countQuery.WhereEq("user_id", user.ID)
	}
	counts, err := countQuery.Select("status").SelectRaw("count(*) as total").GroupBy("status").Get[StatusCount](r)
	if err != nil {
		return web.Fail(err)
	}
	stats := map[string]int64{"draft": 0, "published": 0, "all": 0}
	for _, count := range counts {
		stats[count.Status] = count.Total
		stats["all"] += count.Total
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"posts": posts, "stats": stats})
	}
	if adminaccess.IsRequest(r) {
		categories, err := models.CategoryOptions(r)
		if err != nil {
			return web.Fail(err)
		}
		authors := map[int64]string{}
		for _, post := range posts.Items() {
			if post.User != nil {
				authors[post.UserID] = post.User.Name
			}
		}
		head.Merge(r, head.Head{Title: lang.Text("titles.posts")})
		return inertia.Render("Admin/Posts", inertia.Props{"posts": posts, "search": filters.Search, "statusFilter": filters.Status, "category": filters.Category, "categoryOptions": categories, "authors": authors, "stats": stats})
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.my_posts")})
	return inertia.Render("Posts/Manage", inertia.Props{"posts": posts, "search": filters.Search, "statusFilter": filters.Status, "stats": stats}).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex, nofollow")
}
