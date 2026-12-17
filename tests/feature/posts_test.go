package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCanReadAndSearchPosts(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	user := client.Create(factories.User)
	posts := client.CreateMany(11, factories.Post.For("user", user), func(post *models.Post) {
		post.Title = "Go 博客"
	})
	client.Create(factories.Post.For("user", user), func(post *models.Post) {
		post.Title = "其他文章"
	})

	client.GetJSON("/posts?search=Go").AssertOK().
		AssertJSONCount("data", 10).
		AssertJSONPath("total", 11).
		AssertJSONPath("data.0.id", posts[10].ID).
		AssertJSONMissingPath("data.0.user").
		AssertJSONPathWhere("next_page_url", func(next string) bool {
			return strings.Contains(next, "search=Go") && strings.Contains(next, "page=2")
		})
	client.GetJSON("/posts?search=Go&page=2").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", posts[0].ID)
	client.GetJSON(fmt.Sprintf("/posts/%d", posts[0].ID)).AssertOK().
		AssertJSONPath("body", posts[0].Body).
		AssertJSONPath("user_id", user.ID).
		AssertJSONMissingPath("user")
	client.GetJSON("/posts?search=missing-title").AssertOK().
		AssertJSONCount("data", 0)
}

func TestGuestsCannotWritePosts(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)
	path := fmt.Sprintf("/posts/%d", post.ID)
	input := map[string]any{"title": "新标题", "body": "正文", "version": post.Version}

	client.PostJSON("/posts", input).AssertUnauthorized()
	client.PutJSON(path, input).AssertUnauthorized()
	client.DeleteJSON(path).AssertUnauthorized()
	client.AssertDatabaseCount("posts", 1)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestAuthorsCanCreateUpdateAndDeletePosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	author := client.ActingAs(&user)

	post := author.PostJSON("/posts", map[string]any{
		"title": "第一篇博客", "body": "正文", "user_id": other.ID, "version": 99,
	}).AssertCreated().AssertJSONPath("version", 1).JSON[models.Post]()
	client.AssertDatabaseHas("posts", db.Values{
		"id": post.ID, "user_id": user.ID, "title": "第一篇博客", "body": "正文", "version": 1,
	})

	path := fmt.Sprintf("/posts/%d", post.ID)
	author.PutJSON(path, map[string]any{
		"title": "修改后的标题", "body": "修改后的正文", "version": post.Version, "user_id": other.ID,
	}).AssertOK().AssertJSONPath("version", 2)
	client.AssertDatabaseHas("posts", db.Values{
		"id": post.ID, "user_id": user.ID, "title": "修改后的标题", "body": "修改后的正文", "version": 2,
	})

	author.DeleteJSON(path).AssertNoContent()
	client.AssertModelMissing(&post)
	client.GetJSON(path).AssertNotFound()
}

func TestInvalidPostsDoNotWriteData(t *testing.T) {
	for _, invalid := range []struct {
		name  string
		field string
		title string
		body  string
	}{
		{name: "blank title", field: "title", title: "   ", body: "正文"},
		{name: "blank body", field: "body", title: "标题", body: "   "},
		{name: "long title", field: "title", title: strings.Repeat("字", 256), body: "正文"},
		{name: "long body", field: "body", title: "标题", body: strings.Repeat("字", 60001)},
	} {
		t.Run(invalid.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			client.ActingAs(&user).PostJSON("/posts", map[string]any{
				"title": invalid.title, "body": invalid.body,
			}).AssertStatus(422).AssertInvalid(invalid.field)
			client.AssertDatabaseCount("posts", 0)
		})
	}
}

func TestAuthorsCannotOverwriteANewerPostVersion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	author := client.ActingAs(&user)
	path := fmt.Sprintf("/posts/%d", post.ID)

	author.PutJSON(path, map[string]any{
		"title": "新版本", "body": "新正文", "version": post.Version,
	}).AssertOK().AssertJSONPath("version", post.Version+1)
	author.PutJSON(path, map[string]any{
		"title": "过期版本", "body": "过期正文", "version": post.Version,
	}).AssertConflict()
	client.AssertDatabaseHas("posts", db.Values{
		"id": post.ID, "title": "新版本", "body": "新正文", "version": post.Version + 1,
	})
}

func TestInvalidUpdatesLeavePostsUnchanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	author := client.ActingAs(&user)
	path := fmt.Sprintf("/posts/%d", post.ID)

	author.PutJSON(path, map[string]any{
		"title": "标题", "body": "正文",
	}).AssertStatus(422).AssertInvalid("version")
	author.PutJSON(path, map[string]any{
		"title": "", "body": "正文", "version": post.Version,
	}).AssertStatus(422).AssertInvalid("title")
	client.AssertDatabaseHas("posts", db.Values{
		"id": post.ID, "title": post.Title, "body": post.Body, "version": post.Version,
	})
}

func TestUsersCannotChangeOtherAuthorsPosts(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)
	other := client.Create(factories.User)
	writer := client.ActingAs(&other)
	path := fmt.Sprintf("/posts/%d", post.ID)

	writer.PutJSON(path, map[string]any{
		"title": "越权标题", "body": "越权正文", "version": post.Version,
	}).AssertForbidden()
	writer.DeleteJSON(path).AssertForbidden()
	client.AssertDatabaseHas("posts", db.Values{
		"id": post.ID, "title": post.Title, "body": post.Body, "version": post.Version,
	})
}

func TestMissingAndMalformedPostIDsReturnNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/posts/%d", post.ID)).AssertNoContent()
	author := client.ActingAs(&user)

	for _, id := range []string{fmt.Sprint(post.ID), "invalid", "9223372036854775808"} {
		path := "/posts/" + id
		client.GetJSON(path).AssertNotFound()
		author.PutJSON(path, map[string]any{
			"title": "标题", "body": "正文", "version": post.Version,
		}).AssertNotFound()
		author.DeleteJSON(path).AssertNotFound()
	}
}
