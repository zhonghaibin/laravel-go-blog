package feature_test

import (
	"app/services"
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func newSiteGuest(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	options := []laraveltest.Option{laraveltest.Env(map[string]string{
		"DATABASE_URL": "", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory",
		"QUEUE_CONNECTION": "sync", "INERTIA_SSR": "false", "OTEL_SDK_DISABLED": "true",
	})}
	client := laraveltest.New(t, bootstrap.Options(), append(options, with...)...)
	services.From(client.Context()).LoadSiteSettings = func(context.Context) (models.SiteSetting, error) {
		return models.SiteSetting{ID: 1, RequireEmailVerification: true, Indexable: true, RegistrationOpen: true, Version: 1}, nil
	}
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, user *models.User) (models.AdminAccess, error) {
		if user.IsAdmin {
			return models.AccessFor(ctx, user), nil
		}
		return models.AdminAccess{UserID: user.ID, Permissions: []string{}}, nil
	}
	services.From(client.Context()).LoadMailSettings = func(context.Context) (models.MailSetting, error) { return models.MailSetting{}, nil }
	return client
}

func TestSiteGuestPagesRenderWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login").
		AssertProp("auth.user", nil).AssertTitle("登录 · 日常随笔")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register").
		AssertProp("auth.user", nil).AssertTitle("注册 · 日常随笔")
	client.Get("/missing-page").AssertNotFound()
}

func TestSiteGuestWriteRoutesRedirectToLoginWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)

	client.Get("/manage").AssertRedirect("/login")
	client.Get("/posts/create").AssertRedirect("/login")
	client.Get("/posts/123/edit").AssertRedirect("/login")
	client.Post("/posts", url.Values{"title": {"标题"}, "body": {"正文"}}).AssertRedirect("/login")
	client.GetJSON("/posts/create").AssertUnauthorized()
}

func TestSiteHomeAndArticlePagesRender(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	path := fmt.Sprintf("/posts/%d", post.ID)

	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).AssertProp("posts.data.0.id", post.ID).
		AssertProp("auth.user", nil).AssertTitle("文章 · 日常随笔")
	client.Get(path).AssertOK().AssertInertia("Posts/Show").
		AssertProp("author", user.Name).AssertProp("canEdit", false).
		AssertPropMissing("post.user").AssertProp("post.body", post.Body)
	client.ActingAs(&user).Get(path).AssertOK().AssertInertia("Posts/Show").
		AssertProp("canEdit", true).AssertProp("auth.user.id", user.ID).AssertPropMissing("auth.user.email")
	client.ActingAs(&user).Get(path+"/edit").AssertOK().AssertInertia("Posts/Edit").
		AssertProp("post.version", post.Version)
	other := client.Create(factories.User)
	client.ActingAs(&other).Get(path + "/edit").AssertForbidden()
}

func TestSiteWebFormsRedirectAfterWriting(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	author := client.ActingAs(&user)

	author.Get("/posts/create").AssertOK().AssertInertia("Posts/Create")
	created := author.Post("/posts", url.Values{"title": {"网页文章"}, "body": {"网页正文"}}).
		AssertSessionHas("status", "文章已发布。")

	client.AssertDatabaseHas("posts", db.Values{"title": "网页文章", "user_id": user.ID})
	post := client.GetJSON("/posts").AssertOK().JSON[struct {
		Data []models.Post `json:"data"`
	}]().Data[0]
	path := fmt.Sprintf("/posts/%d", post.ID)
	created.AssertRedirect(path)
	form := url.Values{"title": {"新标题"}, "body": {"新正文"}, "version": {fmt.Sprint(post.Version)}}

	author.From(path+"/edit").Put(path, form).AssertRedirect(path)
	author.From(path+"/edit").Put(path, form).AssertRedirect(path + "/edit").AssertInvalid("version")
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "新标题", "version": post.Version + 1})
	author.Delete(path).AssertRedirect("/manage")
	client.AssertModelMissing(&post)
}

func TestSiteWebRegistrationAndLoginRedirect(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name": {"博主"}, "email": {"author@example.com"},
		"password": {"secret123"}, "password_confirmation": {"secret123"},
	}).AssertRedirect("/login").AssertGuest()
	client.Post("/login", url.Values{"email": {"author@example.com"}, "password": {"secret123"}}).
		AssertRedirect("/").AssertAuthenticated()
	client.Get("/login").AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestSiteRejectsInvalidRichTextWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	author := client.ActingAs(&models.User{EmailVerifiedAt: new(time.Now()), ID: 42, Name: "作者"})
	for _, body := range []string{"<p><br></p>", "<p>&nbsp;</p>", "<script>bad()</script>"} {
		author.PostJSON("/posts", map[string]any{"title": "标题", "body": body, "body_format": "html", "status": "draft"}).AssertStatus(422).AssertInvalid("body")
	}
	author.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文", "status": "invalid"}).AssertStatus(422).AssertInvalid("status")
	author.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文", "body_format": "invalid"}).AssertStatus(422).AssertInvalid("body_format")
	author.From("/posts/create").Post("/posts", url.Values{"title": {"标题"}, "body": {"<p><br></p>"}, "body_format": {"html"}}).AssertRedirect("/posts/create").AssertInvalid("body")
}

func TestSiteDraftsAreOnlyVisibleToTheirAuthor(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	draft := client.Create(factories.Post.For("user", owner), func(post *models.Post) {
		post.Title = "私密草稿"
		post.Category = "私密分类"
		post.Status = models.PostDraft
	})
	published := client.Create(factories.Post.For("user", owner))
	path := fmt.Sprintf("/posts/%d", draft.ID)
	client.GetJSON("/posts").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", published.ID)
	client.GetJSON("/posts?search=私密").AssertOK().AssertJSONCount("data", 0)
	client.Get("/").AssertOK().AssertProp("categories.0", published.Category).AssertPropMissing("categories.1")
	client.Get("/feed.xml").AssertOK().AssertDontSee("私密草稿").AssertDontSee("私密分类")
	client.GetJSON(path).AssertNotFound()
	client.ActingAs(&other).GetJSON(path).AssertNotFound()
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Posts/Show").AssertHeader("X-Robots-Tag", "noindex, nofollow").AssertProp("post.status", "draft")
	client.ActingAs(&owner).Get("/manage?status=draft").AssertOK().AssertInertia("Posts/Manage").AssertProp("posts.total", 1).AssertProp("stats.draft", 1)
	client.ActingAs(&other).Get("/manage").AssertOK().AssertProp("posts.total", 0)
}

func TestSiteRichTextCanBeSavedPublishedAndWithdrawn(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Category, func(category *models.Category) { category.Name, category.NameKey = "技术", "技术" })
	user := client.Create(factories.User)
	author := client.ActingAs(&user)
	post := author.PostJSON("/posts", map[string]any{"title": "富文本", "body": `<h2>第一节</h2><p><strong>正文</strong></p><script>bad()</script>`, "body_format": "html", "status": "draft", "category": "技术", "summary": "自定义摘要"}).AssertCreated().AssertJSONPath("status", "draft").AssertJSONPath("published_at", nil).JSON[models.Post]()
	path := fmt.Sprintf("/posts/%d", post.ID)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "body": `<h2>第一节</h2><p><strong>正文</strong></p>`})
	author.PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version, "status": "published", "summary": ""}).AssertOK().AssertJSONPath("summary", "").AssertJSONPath("status", "published")
	client.GetJSON("/posts?category=技术").AssertOK().AssertJSONCount("data", 1)
	client.Get(path).AssertOK().AssertProp("headings.0.text", "第一节")
	author.DeleteJSON(path, map[string]any{"version": post.Version}).AssertConflict()
	author.PutJSON(path, map[string]any{"title": post.Title, "body": post.Body, "version": post.Version + 1, "status": "draft"}).AssertOK()
	client.GetJSON(path).AssertNotFound()
	client.GetJSON("/posts?category=技术").AssertOK().AssertJSONCount("data", 0)
}
