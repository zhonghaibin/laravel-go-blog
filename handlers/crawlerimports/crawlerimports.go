package crawlerimports

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Input struct {
	Version    int64  `json:"version"`
	CategoryID *int64 `json:"category_id"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("posts.manage")); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("article")
	if err != nil {
		return web.Fail(err)
	}
	postID, err := actions.ImportCrawledArticle(r, sourceID, id, form.Version, form.CategoryID)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"post_id": postID})
	}
	return web.Redirect("/admin/posts/"+strconv.FormatInt(postID, 10)+"/edit").With("status", lang.Text("crawlers.imported"))
}
