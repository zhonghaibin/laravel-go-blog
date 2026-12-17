package comments

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Input struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(2000).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ParentID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.parent_id")).Invalid(lang.Text("validation.invalid")),
	)
}

type UpdateInput struct {
	Body    string `json:"body"`
	Version int64  `json:"version"`
}

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(2000).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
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
	post, err := model.Query[models.Post]().WhereEq("status", models.PostPublished).FromRoute(r, "post")
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	comments, err := models.PublicComments().WhereEq("post_id", post.ID).With("user").OrderBy("id").Paginate(r, r.Page(20))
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
	return web.JSON(comments.Map(func(comment models.Comment) models.CommentView {
		view := comment.ForReading()
		view.LikesCount, view.Liked = likes[comment.ID].Count, likes[comment.ID].Liked
		return view
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if strings.TrimSpace(form.Body) == "" {
		return web.Invalid("body", lang.Text("comments.body_required"))
	}
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	comment, err := actions.CreateComment(r, post.ID, form.ParentID, form.Body)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.Created(comment.ForReading())
	}
	message := lang.Text("comments.published")
	if comment.Status == models.CommentPending {
		message = lang.Text("comments.pending")
	}
	return web.Back().With("status", message)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateInput]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if strings.TrimSpace(form.Body) == "" {
		return web.Invalid("body", lang.Text("comments.body_required"))
	}
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := auth.Authorize(r, models.UpdateComment(&comment)); err != nil {
		return adminaccess.Failure(r, err)
	}
	comment, err = actions.UpdateComment(r, comment, form.Body, form.Version)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(comment.ForReading())
	}
	return web.Back().With("status", lang.Text("comments.updated"))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DeleteInput]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := auth.Authorize(r, models.DeleteComment(&comment)); err != nil {
		return adminaccess.Failure(r, err)
	}
	if err := actions.DeleteComment(r, comment, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Back().With("status", lang.Text("comments.deleted"))
}
