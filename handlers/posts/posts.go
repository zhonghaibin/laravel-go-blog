package posts

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
	"app/support/adminaccess"
	"app/support/richtext"
)

type PostFilters struct {
	Search   string `json:"search"`
	Category string `json:"category"`
}

func (f *PostFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Category, rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.category")).Invalid(lang.Text("validation.invalid")),
	)
}

type StorePost struct {
	CommentsEnabled *bool                         `json:"comments_enabled"`
	Title           string                        `json:"title"`
	Body            string                        `json:"body"`
	BodyFormat      *string                       `json:"body_format"`
	Summary         validation.Sometimes[*string] `json:"summary"`
	SEOTitle        validation.Sometimes[*string] `json:"seo_title"`
	SEODescription  validation.Sometimes[*string] `json:"seo_description"`
	SEONoindex      *bool                         `json:"seo_noindex"`
	Category        *string                       `json:"category"`
	CategoryID      *int64                        `json:"category_id"`
	Status          *string                       `json:"status"`
	Version         int64                         `json:"version"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CommentsEnabled).Label(lang.Text("attributes.comments_enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEONoindex).Label(lang.Text("attributes.seo_noindex")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Title, rule.Required.Message(lang.Text("validation.required")), rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body, rule.Required.Message(lang.Text("validation.required")), rule.Max(200000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.BodyFormat, rule.In("plain", "html").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.body_format")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Summary, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.summary")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEOTitle, rule.Max(70).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.seo_title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEODescription, rule.Max(200).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.seo_description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Category, rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.category")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In(models.PostDraft, models.PostPublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
	)
}

type UpdatePost StorePost

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CommentsEnabled).Label(lang.Text("attributes.comments_enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEONoindex).Label(lang.Text("attributes.seo_noindex")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Title, rule.Required.Message(lang.Text("validation.required")), rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body, rule.Required.Message(lang.Text("validation.required")), rule.Max(200000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.BodyFormat, rule.In("plain", "html").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.body_format")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Summary, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.summary")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEOTitle, rule.Max(70).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.seo_title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SEODescription, rule.Max(200).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.seo_description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Category, rule.Max(50).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.category")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CategoryID, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.category_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Status, rule.In(models.PostDraft, models.PostPublished).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

type DeletePost struct {
	Version *int64 `json:"version"`
}

func (f *DeletePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[PostFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Post]().With("user").WhereEq("status", models.PostPublished)
	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereLike("title", "%"+filters.Search+"%", false).OrWhereLike("summary", "%"+filters.Search+"%", false)
		})
	}
	if filters.Category != "" {
		query = query.WhereEq("category", filters.Category)
	}
	posts, err := query.Latest("published_at").Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	postIDs := make([]int64, 0, len(posts.Items()))
	for _, post := range posts.Items() {
		postIDs = append(postIDs, post.ID)
	}
	commentCounts, err := models.PublicCommentCounts(r, postIDs)
	if err != nil {
		return web.Fail(err)
	}
	likes, err := models.PostLikeStates(r, postIDs)
	if err != nil {
		return web.Fail(err)
	}

	posts = posts.Appends(url.Values{"search": {filters.Search}, "category": {filters.Category}}).Map(func(post models.Post) models.Post {
		post = post.ForReading()
		post.CommentsCount = commentCounts[post.ID]
		post.LikesCount, post.Liked = likes[post.ID].Count, likes[post.ID].Liked
		if !r.ExpectsJSON() {
			post.Body = ""
		}
		return post
	})
	if r.ExpectsJSON() {
		return web.JSON(posts)
	}
	categoryOptions, err := model.Query[models.Category]().WhereEq("is_visible", true).OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	categories := make([]string, 0, len(categoryOptions))
	for _, category := range categoryOptions {
		categories = append(categories, category.Name)
	}
	navigation, err := models.PublicNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	authors := make(map[int64]string)
	for _, post := range posts.Items() {
		if post.User != nil {
			authors[post.UserID] = post.User.Name
		}
	}
	sidebar, err := models.LoadHomeSidebar(r, services.From(r).Site)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, services.From(r).SEO.Listing(posts.CurrentPage(), filters.Category, filters.Search))
	response := inertia.Render("Posts/Index", inertia.Props{"posts": posts, "search": filters.Search, "category": filters.Category, "categories": categories, "authors": authors, "categoryOptions": categoryOptions, "navigation": navigation, "sidebar": sidebar})
	if filters.Search != "" {
		response.WithHeader("X-Robots-Tag", "noindex, follow")
	}
	return response
}

func Show(r *web.Request) *web.Response {
	query := model.Query[models.Post]().With("user")
	if user := models.CurrentUser(r); user == nil {
		query = query.WhereEq("status", models.PostPublished)
	} else if !models.HasAdminPermission(r, user, "posts.view") {
		query = query.WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("status", models.PostPublished).OrWhereEq("user_id", user.ID)
		})
	}
	post, err := query.FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}
	counts, err := models.PublicCommentCounts(r, []int64{post.ID})
	if err != nil {
		return web.Fail(err)
	}
	likes, err := models.PostLikeStates(r, []int64{post.ID})
	if err != nil {
		return web.Fail(err)
	}
	post.LikesCount, post.Liked = likes[post.ID].Count, likes[post.ID].Liked
	post.CommentsCount = counts[post.ID]
	post = post.ForReading()
	if r.ExpectsJSON() {
		response := web.JSON(post).WithHeader("Cache-Control", "private, no-store")
		if post.Status != models.PostPublished || post.SEONoindex {
			response.WithHeader("X-Robots-Tag", "noindex, nofollow")
		}
		return response
	}
	author := lang.Text("common.author")
	if post.User != nil {
		author = post.User.Name
	}
	canEdit, err := auth.Can(r, models.UpdatePost(&post))
	if err != nil {
		return web.Fail(err)
	}
	related, err := model.Query[models.Post]().WhereEq("status", models.PostPublished).WhereEq("category", post.Category).WhereNe("id", post.ID).Latest("published_at").OrderByDesc("id").Limit(3).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	relatedIDs := make([]int64, 0, len(related))
	for _, relatedPost := range related {
		relatedIDs = append(relatedIDs, relatedPost.ID)
	}
	relatedLikes, err := models.PostLikeStates(r, relatedIDs)
	if err != nil {
		return web.Fail(err)
	}
	for i := range related {
		related[i].LikesCount, related[i].Liked = relatedLikes[related[i].ID].Count, relatedLikes[related[i].ID].Liked
		related[i] = related[i].ForReading()
		related[i].Body = ""
	}
	document := richtext.Render(post.Body, post.BodyFormat)
	navigation, err := models.PublicNavigation(r)
	if err != nil {
		return web.Fail(err)
	}
	sidebar, err := models.LoadHomeSidebar(r, services.From(r).Site)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, services.From(r).SEO.Post(post, author))
	response := inertia.Render("Posts/Show", inertia.Props{"post": post, "author": author, "canEdit": canEdit, "contentHTML": document.HTML, "headings": document.Headings, "related": related, "navigation": navigation, "sidebar": sidebar, "commenting": map[string]any{"enabled": post.Status == models.PostPublished && post.CommentsEnabled && services.From(r).Site.CommentsEnabled, "requires_verification": models.EmailVerificationRequired(r), "requires_approval": services.From(r).Site.CommentsRequireApproval}}).WithHeader("Cache-Control", "private, no-store")
	if post.Status != models.PostPublished || post.SEONoindex {
		response.WithHeader("X-Robots-Tag", "noindex, nofollow")
	}
	return response
}

func Create(r *web.Request) *web.Response {
	categoryOptions, err := models.CategoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.create_post")})
	page := "Posts/Create"
	if adminaccess.IsRequest(r) {
		page = "Admin/PostEditor"
	}
	return inertia.Render(page, inertia.Props{"categoryOptions": categoryOptions}).WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}
	candidate := models.Post{CommentsEnabled: true, UserID: models.CurrentUser(r).ID, Version: 1, BodyFormat: "plain", Status: models.PostPublished}
	if err := fillPost(r, &candidate, form); err != nil {
		return web.Fail(err)
	}
	post, err := db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (models.Post, error) {
		post := candidate
		if err := assignCategory(ctx, &post, form); err != nil {
			return models.Post{}, err
		}
		if err := model.Create(ctx, &post); err != nil {
			return models.Post{}, err
		}
		return post, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.Created(post.ForReading())
	}
	message := lang.Text("posts.published")
	if post.Status == models.PostDraft {
		message = lang.Text("posts.draft_saved")
	}
	if adminaccess.IsRequest(r) {
		return web.RedirectRoute("admin.posts.edit", "post", post.ID).With("status", message)
	}
	return web.RedirectRoute("posts.show", "post", post.ID).With("status", message)
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}
	document := richtext.Render(post.Body, post.BodyFormat)
	categoryOptions, err := models.CategoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.edit_post")})
	page := "Posts/Edit"
	if adminaccess.IsRequest(r) {
		page = "Admin/PostEditor"
	}
	return inertia.Render(page, inertia.Props{"post": post, "initialHTML": document.HTML, "categoryOptions": categoryOptions}).WithHeader("Cache-Control", "private, no-store")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}
	post, err := db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (models.Post, error) {
		post, err := model.Query[models.Post]().LockForUpdate().FromRoute(r.WithContext(ctx), "post")
		if err != nil {
			return models.Post{}, err
		}
		if err := auth.Authorize(ctx, models.UpdatePost(&post)); err != nil {
			return models.Post{}, err
		}
		if post.Version != form.Version {
			return models.Post{}, web.Errorf(http.StatusConflict, "%s", lang.Text("posts.stale"))
		}
		if err := fillPost(ctx, &post, StorePost(form)); err != nil {
			return models.Post{}, err
		}
		if err := assignCategory(ctx, &post, StorePost(form)); err != nil {
			return models.Post{}, err
		}
		post.Version++
		if err := model.Save(ctx, &post); err != nil {
			return models.Post{}, err
		}
		likes, err := models.PostLikeStates(ctx, []int64{post.ID})
		if err != nil {
			return models.Post{}, err
		}
		post.LikesCount, post.Liked = likes[post.ID].Count, likes[post.ID].Liked

		return post, nil
	})
	if err != nil {
		return writeFailure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(post.ForReading())
	}
	message := lang.Text("posts.saved")
	if post.Status == models.PostDraft {
		message = lang.Text("posts.draft_saved")
	}
	if adminaccess.IsRequest(r) {
		return web.RedirectRoute("admin.posts.edit", "post", post.ID).With("status", message)
	}
	return web.RedirectRoute("posts.show", "post", post.ID).With("status", message)
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DeletePost]()
	if err != nil {
		return web.Fail(err)
	}
	if adminaccess.IsRequest(r) && form.Version == nil {
		return web.Invalid("version", lang.Text("posts.version_required"))
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		post, err := model.Query[models.Post]().LockForUpdate().FromRoute(r.WithContext(ctx), "post")
		if err != nil {
			return err
		}
		if err := auth.Authorize(ctx, models.DeletePost(&post)); err != nil {
			return err
		}
		if form.Version != nil && post.Version != *form.Version {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("posts.stale_delete"))
		}
		return model.Delete(ctx, &post)
	})
	if err != nil {
		return writeFailure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	if adminaccess.IsRequest(r) {
		return web.Redirect("/admin/posts").With("status", lang.Text("posts.deleted"))
	}
	return web.RedirectRoute("authorposts.index").With("status", lang.Text("posts.deleted"))
}

func fillPost(ctx context.Context, post *models.Post, form StorePost) error {
	if form.CommentsEnabled != nil {
		post.CommentsEnabled = *form.CommentsEnabled
	}
	if form.BodyFormat != nil {
		post.BodyFormat = *form.BodyFormat
	}
	body := form.Body
	if post.BodyFormat == "html" {
		body = richtext.Sanitize(body)
	}
	document := richtext.Render(body, post.BodyFormat)
	if document.Text == "" {
		return &web.InputError{Fields: validation.Errors{{Field: "body", Messages: []string{lang.Text("posts.body_required")}}}}
	}
	if utf8.RuneCountInString(document.Text) > 60000 {
		return &web.InputError{Fields: validation.Errors{{Field: "body", Messages: []string{lang.Text("posts.body_too_long")}}}}
	}
	post.Title, post.Body = strings.TrimSpace(form.Title), body
	if form.SEOTitle.Present {
		post.SEOTitle = ""
		if form.SEOTitle.Value != nil {
			post.SEOTitle = strings.TrimSpace(*form.SEOTitle.Value)
		}
	}
	if form.SEODescription.Present {
		post.SEODescription = ""
		if form.SEODescription.Value != nil {
			post.SEODescription = strings.TrimSpace(*form.SEODescription.Value)
		}
	}
	if form.SEONoindex != nil {
		post.SEONoindex = *form.SEONoindex
	}
	if form.Summary.Present {
		post.Summary = ""
		if form.Summary.Value != nil {
			post.Summary = strings.TrimSpace(*form.Summary.Value)
		}
	}

	if form.Status != nil {
		post.Status = *form.Status
	}
	if post.Status == models.PostPublished && post.PublishedAt == nil {
		now := date.Now(ctx)
		post.PublishedAt = &now
	}
	return nil
}

func writeFailure(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() && web.StatusOf(err) == http.StatusConflict {
		return web.Invalid("version", lang.Text("posts.preserve_changes"))
	}
	return web.Fail(err)
}

func assignCategory(ctx context.Context, post *models.Post, form StorePost) error {
	query := model.Query[models.Category]().SharedLock()
	explicitName := form.Category != nil && strings.TrimSpace(*form.Category) != ""
	switch {
	case form.CategoryID != nil:
		query = query.WhereEq("id", *form.CategoryID)
	case explicitName:
		query = query.WhereEq("name_key", models.CategoryKey(*form.Category))
	case post.CategoryID != nil:
		query = query.WhereEq("id", *post.CategoryID)
	case post.Category != "":
		query = query.WhereEq("name_key", models.CategoryKey(post.Category))
	default:
		query = query.WhereEq("is_default", true)
	}
	category, err := query.First(ctx)
	if db.IsNotFound(err) {
		return &web.InputError{Fields: validation.Errors{{Field: "category", Messages: []string{lang.Text("posts.category_missing")}}}}
	}
	if err != nil {
		return err
	}
	if form.CategoryID != nil && explicitName && models.CategoryKey(*form.Category) != category.NameKey {
		return &web.InputError{Fields: validation.Errors{{Field: "category", Messages: []string{lang.Text("posts.category_mismatch")}}}}
	}
	user := models.CurrentUser(ctx)
	unchanged := (post.CategoryID != nil && *post.CategoryID == category.ID) || (post.CategoryID == nil && models.CategoryKey(post.Category) == category.NameKey)
	if !category.IsVisible && !unchanged && !models.HasAdminPermission(ctx, user, "posts.manage") {
		return &web.InputError{Fields: validation.Errors{{Field: "category", Messages: []string{lang.Text("posts.category_hidden")}}}}
	}
	post.CategoryID, post.Category = &category.ID, category.Name
	return nil
}
