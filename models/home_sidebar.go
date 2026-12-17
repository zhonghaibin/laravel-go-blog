package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/support/richtext"
)

type SidebarVisibility struct {
	ActiveUsers    bool `json:"active_users"`
	PopularPosts   bool `json:"popular_posts"`
	LatestComments bool `json:"latest_comments"`
}

type HomeSidebar struct {
	Visibility     SidebarVisibility `json:"visibility"`
	ActiveUsers    []ActiveUser      `json:"active_users"`
	PopularPosts   []PopularPost     `json:"popular_posts"`
	LatestComments []SidebarComment  `json:"latest_comments"`
}

type ActiveUser struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	AvatarURL     string `json:"avatar_url"`
	PostsCount    int64  `json:"posts_count"`
	CommentsCount int64  `json:"comments_count"`
	ActivityCount int64  `json:"activity_count"`
}

type PopularPost struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	LikesCount    int64  `json:"likes_count"`
	CommentsCount int64  `json:"comments_count"`
}

type SidebarComment struct {
	ID         int64     `json:"id"`
	PostID     int64     `json:"post_id"`
	PostTitle  string    `json:"post_title"`
	AuthorID   int64     `json:"author_id"`
	AuthorName string    `json:"author_name"`
	AvatarURL  string    `json:"avatar_url"`
	Body       string    `json:"-"`
	Excerpt    string    `json:"excerpt" db:"-"`
	CreatedAt  time.Time `json:"created_at"`
}

func LoadHomeSidebar(ctx context.Context, settings SiteSetting) (HomeSidebar, error) {
	sidebar := HomeSidebar{
		Visibility:     SidebarVisibility{ActiveUsers: settings.ShowActiveUsers, PopularPosts: settings.ShowPopularPosts, LatestComments: settings.ShowLatestComments},
		ActiveUsers:    []ActiveUser{},
		PopularPosts:   []PopularPost{},
		LatestComments: []SidebarComment{},
	}
	visibleComments := publicSidebarComments()
	if settings.ShowActiveUsers {
		since := date.Now(ctx).AddDate(0, 0, -30)
		recentPosts := db.Table("posts").WhereEq("status", PostPublished).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereGe("published_at", since).OrWhereGroup(func(q *db.Query) *db.Query {
					return q.WhereNull("published_at").WhereGe("created_at", since)
				})
			}).
			Select("user_id").SelectRaw("COUNT(*) AS posts_count, 0 AS comments_count").GroupBy("user_id")
		recentComments := visibleComments.WhereGe("comments.created_at", since).
			Select("comments.user_id as user_id").SelectRaw("0 AS posts_count, COUNT(*) AS comments_count").
			GroupBy("comments.user_id")
		activity := db.TableSub(recentPosts.UnionAll(recentComments), "contributions").
			Select("user_id").SelectRaw("SUM(posts_count) AS posts_count, SUM(comments_count) AS comments_count").
			GroupBy("user_id")

		users, err := db.Table("users").
			JoinSub(activity, "activity", "activity.user_id", "=", "users.id").
			Select("users.id", "users.name", "users.avatar_url", "activity.posts_count", "activity.comments_count").
			SelectRaw("(activity.posts_count + activity.comments_count) AS activity_count").
			OrderByDesc("activity_count").OrderByDesc("users.id").Limit(6).Get[ActiveUser](ctx)
		if err != nil {
			return HomeSidebar{}, err
		}
		sidebar.ActiveUsers = append(sidebar.ActiveUsers, users...)
	}

	if settings.ShowPopularPosts {
		likes := db.Table("post_likes").Select("post_id").SelectRaw("COUNT(*) AS total").GroupBy("post_id")
		commentCounts := visibleComments.Select("comments.post_id as post_id").
			SelectRaw("COUNT(*) AS total").GroupBy("comments.post_id")
		posts, err := db.Table("posts").WhereEq("posts.status", PostPublished).
			LeftJoinSub(likes, "likes", "likes.post_id", "=", "posts.id").
			LeftJoinSub(commentCounts, "discussion", "discussion.post_id", "=", "posts.id").
			Select("posts.id", "posts.title").
			SelectRaw("COALESCE(likes.total, 0) AS likes_count, COALESCE(discussion.total, 0) AS comments_count").
			OrderByDesc("likes_count").OrderByDesc("comments_count").
			OrderByDesc("posts.published_at").OrderByDesc("posts.id").Limit(5).Get[PopularPost](ctx)
		if err != nil {
			return HomeSidebar{}, err
		}
		sidebar.PopularPosts = append(sidebar.PopularPosts, posts...)
	}

	if settings.ShowLatestComments {
		comments, err := visibleComments.
			Select("comments.id", "comments.post_id", "comments.body", "comments.created_at",
				"posts.title as post_title", "users.id as author_id", "users.name as author_name", "users.avatar_url").
			OrderByDesc("comments.created_at").OrderByDesc("comments.id").Limit(5).Get[SidebarComment](ctx)
		if err != nil {
			return HomeSidebar{}, err
		}
		for _, comment := range comments {
			comment.Excerpt = richtext.Excerpt(comment.Body, 80)
			comment.Body = ""
			sidebar.LatestComments = append(sidebar.LatestComments, comment)
		}
	}
	return sidebar, nil
}

func publicSidebarComments() *db.Query {
	return db.Table("comments").
		Join("posts", "posts.id", "=", "comments.post_id").
		Join("users", "users.id", "=", "comments.user_id").
		WhereEq("posts.status", PostPublished).
		WhereNull("comments.removed_at").
		WhereIn("comments.id", PublicComments().Select("id"))
}
