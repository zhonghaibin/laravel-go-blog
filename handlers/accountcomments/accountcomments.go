package accountcomments

import (
	"net/url"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
)

type CommentView struct {
	models.CommentView
	CanEdit   bool   `json:"can_edit"`
	PostTitle string `json:"post_title"`
}

type Filters struct {
	Status string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.CommentPending, models.CommentApproved, models.CommentRejected).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Comment]().With("user", "post").WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("removed_at")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	comments, err := query.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(comments.Items()))
	for _, comment := range comments.Items() {
		ids = append(ids, comment.ID)
	}
	likes, err := models.CommentLikeStates(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	page := comments.Appends(url.Values{"status": {filters.Status}}).Map(func(comment models.Comment) CommentView {
		comment.LikesCount, comment.Liked = likes[comment.ID].Count, likes[comment.ID].Liked
		view := CommentView{CommentView: comment.ForReading()}
		if comment.Post != nil {
			view.PostTitle = comment.Post.Title
			view.CanEdit = services.From(r).Site.CommentsEnabled && comment.Post.CommentsEnabled && comment.Post.Status == models.PostPublished
		}
		return view
	})
	if r.ExpectsJSON() {
		return web.JSON(page)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.my_comments")})
	return inertia.Render("Account/Comments", inertia.Props{"comments": page, "filters": filters})
}
