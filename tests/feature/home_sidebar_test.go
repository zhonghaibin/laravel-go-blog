package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHomeSidebarRanksPublicActivityAndPopularity(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	now := date.Now(client.Context())
	author := client.Create(factories.User)
	reader := client.Create(factories.User)
	inactive := client.Create(factories.User)
	popular := client.Create(factories.Post.For("user", author), func(post *models.Post) {
		post.PublishedAt = &now
	})
	discussed := client.Create(factories.Post.For("user", author), func(post *models.Post) {
		post.PublishedAt = &now
	})
	old := now.AddDate(0, 0, -31)
	client.Create(factories.Post.For("user", inactive), func(post *models.Post) {
		post.PublishedAt, post.CreatedAt = &old, old
	})
	client.CreateMany(3, factories.Comment.For("post", discussed).For("user", reader), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
	})
	for _, user := range []models.User{author, reader} {
		like := models.PostLike{PostID: popular.ID, UserID: user.ID, CreatedAt: now}
		if err := model.Create(client.Context(), &like); err != nil {
			t.Fatal(err)
		}
	}
	like := models.PostLike{PostID: discussed.ID, UserID: reader.ID, CreatedAt: now}
	if err := model.Create(client.Context(), &like); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.active_users.0.id", reader.ID).
		AssertProp("sidebar.active_users.0.activity_count", 3).
		AssertProp("sidebar.active_users.0.posts_count", 0).
		AssertProp("sidebar.active_users.0.comments_count", 3).
		AssertProp("sidebar.active_users.1.id", author.ID).
		AssertPropMissing("sidebar.active_users.2").
		AssertPropMissing("sidebar.active_users.0.email").
		AssertPropMissing("sidebar.active_users.0.password").
		AssertProp("sidebar.popular_posts.0.id", popular.ID).
		AssertProp("sidebar.popular_posts.0.likes_count", 2).
		AssertProp("sidebar.popular_posts.1.id", discussed.ID).
		AssertProp("sidebar.popular_posts.1.comments_count", 3)

	client.ActingAs(&author).Get("/?search=no-matching-title").AssertOK().AssertInertia("Posts/Index").
		AssertProp("posts.total", 0).
		AssertProp("sidebar.popular_posts.0.id", popular.ID).
		AssertProp("sidebar.active_users.0.id", reader.ID)
}

func TestHomeSidebarHidesDraftsAndNonpublicComments(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	owner := client.Create(factories.User)
	reader := client.Create(factories.User)
	hidden := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", owner))
	draft := client.Create(factories.Post.For("user", hidden), func(post *models.Post) {
		post.Status = models.PostDraft
	})
	visible := client.Create(factories.Comment.For("post", post).For("user", reader), func(comment *models.Comment) {
		comment.Status, comment.Body = models.CommentApproved, strings.Repeat("公开内容", 50)
	})
	client.Create(factories.Comment.For("post", draft).For("user", hidden), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
	})
	for _, status := range []string{models.CommentPending, models.CommentRejected} {
		parent := client.Create(factories.Comment.For("post", post).For("user", hidden), func(comment *models.Comment) {
			comment.Status = status
		})
		client.Create(factories.Comment.For("post", post).For("user", hidden), func(comment *models.Comment) {
			comment.Status, comment.ParentID = models.CommentApproved, &parent.ID
		})
	}
	now := date.Now(client.Context())
	client.Create(factories.Comment.For("post", post).For("user", hidden), func(comment *models.Comment) {
		comment.Status, comment.RemovedAt = models.CommentApproved, &now
	})

	client.ActingAs(&owner).Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.popular_posts.0.id", post.ID).
		AssertProp("sidebar.popular_posts.0.comments_count", 1).
		AssertPropMissing("sidebar.popular_posts.1").
		AssertProp("sidebar.latest_comments.0.id", visible.ID).
		AssertProp("sidebar.latest_comments.0.author_id", reader.ID).
		AssertProp("sidebar.latest_comments.0.excerpt", strings.Repeat("公开内容", 20)+"…").
		AssertPropMissing("sidebar.latest_comments.0.body").
		AssertPropMissing("sidebar.latest_comments.0.email").
		AssertPropMissing("sidebar.latest_comments.1").
		AssertPropMissing("sidebar.active_users.2")

	if err := model.Update(client.Context(), &post, db.Values{"status": models.PostDraft}); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.active_users", []any{}).
		AssertProp("sidebar.popular_posts", []any{}).
		AssertProp("sidebar.latest_comments", []any{})
}

func TestHomeSidebarLimitsAndStableOrder(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.active_users", []any{}).
		AssertProp("sidebar.popular_posts", []any{}).
		AssertProp("sidebar.latest_comments", []any{})

	var lastUser models.User
	var lastPost models.Post
	var lastComment models.Comment
	for range 8 {
		lastUser = client.Create(factories.User)
		lastPost = client.Create(factories.Post.For("user", lastUser))
		lastComment = client.Create(factories.Comment.For("post", lastPost).For("user", lastUser), func(comment *models.Comment) {
			comment.Status, comment.Body = models.CommentApproved, "最近讨论"
		})
	}
	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.active_users.0.id", lastUser.ID).
		AssertProp("sidebar.active_users.0.activity_count", 2).
		AssertProp("sidebar.active_users.5.activity_count", 2).
		AssertPropMissing("sidebar.active_users.6").
		AssertProp("sidebar.popular_posts.0.id", lastPost.ID).
		AssertProp("sidebar.popular_posts.4.comments_count", 1).
		AssertPropMissing("sidebar.popular_posts.5").
		AssertProp("sidebar.latest_comments.0.id", lastComment.ID).
		AssertProp("sidebar.latest_comments.4.excerpt", "最近讨论").
		AssertPropMissing("sidebar.latest_comments.5")

	client.GetJSON(fmt.Sprintf("/posts?search=%s", "no-matching-title")).AssertOK().
		AssertJSONPath("total", 0).
		AssertJSONMissingPath("sidebar")
}

func TestHomeSidebarKeepsPublicRepliesAfterParentRemoval(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	removedAt := date.Now(client.Context()).Add(-time.Hour)
	parent := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) {
		comment.Status, comment.RemovedAt = models.CommentApproved, &removedAt
	})
	reply := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) {
		comment.Status, comment.ParentID = models.CommentApproved, &parent.ID
	})
	client.Get("/").AssertOK().AssertInertia("Posts/Index").
		AssertProp("sidebar.latest_comments.0.id", reply.ID).
		AssertPropMissing("sidebar.latest_comments.1").
		AssertProp("sidebar.popular_posts.0.comments_count", 1).
		AssertProp("sidebar.active_users.0.comments_count", 1)
}

func TestArticlePagesIncludePublicCommunitySidebar(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	author := client.Create(factories.User)
	reader := client.Create(factories.User)
	published := client.Create(factories.Post.For("user", author))
	draft := client.Create(factories.Post.For("user", author), func(post *models.Post) {
		post.Status = models.PostDraft
	})
	comment := client.Create(factories.Comment.For("post", published).For("user", reader), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
	})
	client.Create(factories.Comment.For("post", draft).For("user", reader), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
	})
	publicPath := fmt.Sprintf("/posts/%d", published.ID)
	draftPath := fmt.Sprintf("/posts/%d", draft.ID)

	client.Get(publicPath).AssertOK().AssertInertia("Posts/Show").
		AssertProp("post.id", published.ID).
		AssertProp("sidebar.popular_posts.0.id", published.ID).
		AssertPropMissing("sidebar.popular_posts.1").
		AssertProp("sidebar.latest_comments.0.id", comment.ID).
		AssertPropMissing("sidebar.latest_comments.1").
		AssertProp("sidebar.active_users.0.comments_count", 1).
		AssertPropMissing("sidebar.active_users.0.email")
	client.GetJSON(publicPath).AssertOK().
		AssertJSONPath("id", published.ID).AssertJSONMissingPath("sidebar")
	client.Get(draftPath).AssertNotFound()
	client.ActingAs(&author).Get(draftPath).AssertOK().AssertInertia("Posts/Show").
		AssertProp("post.status", models.PostDraft).
		AssertProp("canEdit", true).
		AssertProp("sidebar.popular_posts.0.id", published.ID).
		AssertPropMissing("sidebar.popular_posts.1").
		AssertProp("sidebar.latest_comments.0.id", comment.ID).
		AssertPropMissing("sidebar.latest_comments.1")
	client.ActingAs(&reader).Get(draftPath).AssertNotFound()
}
