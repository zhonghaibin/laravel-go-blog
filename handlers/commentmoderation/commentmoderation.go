package commentmoderation

import (
	"net/url"

	"go.laravel.com/auth"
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
	Status string `json:"status"`
	PostID *int64 `json:"post_id"`
	Search string `json:"search"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.CommentPending, models.CommentApproved, models.CommentRejected).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.PostID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.post_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Search, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
	)
}

type Input struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status,
			rule.Required.Message(lang.Text("validation.required")),
			rule.In(models.CommentPending, models.CommentApproved, models.CommentRejected).Message(lang.Text("validation.in")),
		).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return adminaccess.Failure(r, err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	query := model.Query[models.Comment]().With("user", "post").WhereNull("removed_at")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.PostID != nil {
		query = query.WhereEq("post_id", *filters.PostID)
	}
	if filters.Search != "" {
		query = query.WhereLike("body", "%"+filters.Search+"%", false)
	}
	comments, err := query.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	ids := make([]int64, 0, len(comments.Items()))
	for _, comment := range comments.Items() {
		ids = append(ids, comment.ID)
	}
	likes, err := models.CommentLikeStates(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	params := url.Values{"status": {filters.Status}, "search": {filters.Search}}
	if filters.PostID != nil {
		params.Set("post_id", r.URL.Query().Get("post_id"))
	}
	page := comments.Appends(params).Map(func(comment models.Comment) map[string]any {
		comment.LikesCount, comment.Liked = likes[comment.ID].Count, likes[comment.ID].Liked
		title := ""
		if comment.Post != nil {
			title = comment.Post.Title
		}
		return map[string]any{"comment": comment.ForReading(), "moderated_by": comment.ModeratedBy, "moderated_at": comment.ModeratedAt, "post_title": title}
	})
	if r.ExpectsJSON() {
		return web.JSON(page)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.comments")})
	return inertia.Render("Admin/Comments", inertia.Props{"comments": page, "filters": filters})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return adminaccess.Failure(r, err)
	}
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	comment, err = actions.ModerateComment(r, comment, form.Status, form.Version)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if !r.ExpectsJSON() {
		return web.Back().With("status", lang.Text("comments.moderated"))
	}
	return web.JSON(map[string]any{"id": comment.ID, "status": comment.Status, "version": comment.Version,
		"moderated_by": comment.ModeratedBy, "moderated_at": comment.ModeratedAt})
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "comments.view"
	}
	return "comments.manage"
}
