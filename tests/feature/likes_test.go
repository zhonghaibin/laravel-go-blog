package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestPostLikesAreIdempotentAndAppearInContentResponses(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	author := client.Create(factories.User)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", author))
	path := fmt.Sprintf("/posts/%d", post.ID)
	reader := client.ActingAs(&user)
	client.GetJSON(path+"/like").AssertOK().AssertJSONPath("likes_count", 0).AssertJSONPath("liked", false)
	reader.PostJSON(path+"/like", nil).AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", true)
	reader.PostJSON(path+"/like", nil).AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", true)
	broadcasts.AssertBroadcastedTimes[events.LikeChanged](2)
	client.AssertDatabaseCount("post_likes", 1)
	reader.GetJSON(path).AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", true)
	client.GetJSON(path+"/like").AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", false)
	reader.GetJSON("/posts").AssertOK().AssertJSONPath("data.0.likes_count", 1).AssertJSONPath("data.0.liked", true)
	reader.GetJSON(fmt.Sprintf("/members/%d/posts", author.ID)).AssertOK().AssertJSONPath("data.0.likes_count", 1)
	if err := db.Table("post_likes").Insert(client.Context(), db.Values{"post_id": post.ID, "user_id": user.ID, "created_at": client.Now()}); err == nil {
		t.Fatal("database accepted duplicate user/post likes")
	}
	reader.DeleteJSON(path+"/like").AssertOK().AssertJSONPath("likes_count", 0).AssertJSONPath("liked", false)
	reader.DeleteJSON(path+"/like").AssertOK().AssertJSONPath("likes_count", 0).AssertJSONPath("liked", false)
	broadcasts.AssertBroadcastedTimes[events.LikeChanged](4)
	client.AssertDatabaseEmpty("post_likes")
}

func TestCommentLikesRespectPublicVisibility(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	user := client.Create(factories.User)
	post := client.Create(factories.Post)
	comment := client.Create(factories.Comment.For("post", post), func(comment *models.Comment) { comment.Status = models.CommentApproved })
	path := fmt.Sprintf("/comments/%d/like", comment.ID)
	reader := client.ActingAs(&user)
	reader.PostJSON(path, nil).AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", true)
	reader.PostJSON(path, nil).AssertOK().AssertJSONPath("likes_count", 1)
	reader.GetJSON(fmt.Sprintf("/posts/%d/comments", post.ID)).AssertOK().AssertJSONPath("data.0.likes_count", 1).AssertJSONPath("data.0.liked", true)
	client.GetJSON(path).AssertOK().AssertJSONPath("likes_count", 1).AssertJSONPath("liked", false)
	pending := client.Create(factories.Comment.For("post", post))
	rejected := client.Create(factories.Comment.For("post", post), func(comment *models.Comment) { comment.Status = models.CommentRejected })
	removed := client.Create(factories.Comment.For("post", post), func(comment *models.Comment) {
		comment.Status, comment.RemovedAt = models.CommentApproved, new(client.Now())
	})
	hiddenReply := client.Create(factories.Comment.For("post", post), func(comment *models.Comment) {
		comment.Status, comment.ParentID = models.CommentApproved, &pending.ID
	})
	for _, hidden := range []models.Comment{pending, rejected, removed, hiddenReply} {
		hiddenPath := fmt.Sprintf("/comments/%d/like", hidden.ID)
		client.GetJSON(hiddenPath).AssertNotFound()
		reader.PostJSON(hiddenPath, nil).AssertNotFound()
		reader.DeleteJSON(hiddenPath).AssertNotFound()
	}
	client.AssertDatabaseCount("comment_likes", 1)
	reader.DeleteJSON(path).AssertOK().AssertJSONPath("likes_count", 0)
	reader.DeleteJSON(path).AssertOK().AssertJSONPath("likes_count", 0)
	client.AssertDatabaseEmpty("comment_likes")
}

func TestLikesRejectDraftArticlesAndCascadeOnDeletion(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	draft := client.Create(factories.Post.For("user", user), func(post *models.Post) { post.Status = models.PostDraft })
	path := fmt.Sprintf("/posts/%d/like", draft.ID)
	owner := client.ActingAs(&user)
	client.GetJSON(path).AssertNotFound()
	owner.PostJSON(path, nil).AssertNotFound()
	owner.DeleteJSON(path).AssertNotFound()
	broadcasts.AssertNothingBroadcasted()
	if err := model.Update(client.Context(), &draft, db.Values{"status": models.PostPublished}); err != nil {
		t.Fatal(err)
	}
	owner.PostJSON(path, nil).AssertOK().AssertJSONPath("likes_count", 1)
	broadcasts.AssertBroadcastedTimes[events.LikeChanged](1)
	comment := client.Create(factories.Comment.For("post", draft), func(comment *models.Comment) { comment.Status = models.CommentApproved })
	client.Create(factories.CommentLike.For("comment", comment).For("user", user))
	if err := model.Delete(client.Context(), &draft); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("post_likes").AssertDatabaseEmpty("comment_likes")
}
