package memberposts

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	posts, err := model.Query[models.Post]().WhereEq("user_id", user.ID).WhereEq("status", models.PostPublished).
		OrderByDesc("published_at").OrderByDesc("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(posts.Items()))
	for _, post := range posts.Items() {
		ids = append(ids, post.ID)
	}
	counts, err := models.PublicCommentCounts(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	likes, err := models.PostLikeStates(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(posts.Map(func(post models.Post) models.Post {
		post = post.ForReading()
		post.CommentsCount = counts[post.ID]
		post.LikesCount, post.Liked = likes[post.ID].Count, likes[post.ID].Liked
		post.Body = ""
		return post
	}))
}
