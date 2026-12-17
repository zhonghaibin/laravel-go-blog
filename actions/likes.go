package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/lang"
	"app/models"
)

type likeTarget struct {
	table, column string
	id, authorID  int64
}

func GetLike(ctx context.Context, kind string, id int64) (models.LikeState, error) {
	target, err := findLikeTarget(ctx, kind, id, false)
	if err != nil {
		return models.LikeState{}, err
	}
	return target.state(ctx)
}

func SetLike(ctx context.Context, kind string, id int64, liked bool) (models.LikeState, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return models.LikeState{}, auth.ErrUnauthenticated
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.LikeState, error) {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return models.LikeState{}, err
		}
		ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
		target, err := findLikeTarget(ctx, kind, id, true)
		if err != nil {
			return models.LikeState{}, err
		}
		user, err := model.Query[models.User]().SharedLock().Find(ctx, actor.ID)
		if err != nil {
			return models.LikeState{}, err
		}
		if !models.EmailAllowed(ctx, &user) {
			return models.LikeState{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
		}
		query := db.Table(target.table).WhereEq(target.column, id).WhereEq("user_id", user.ID)
		exists, err := query.Exists(ctx)
		if err != nil {
			return models.LikeState{}, err
		}
		if exists != liked {
			if liked {
				err = db.Table(target.table).Insert(ctx, db.Values{target.column: id, "user_id": user.ID, "created_at": date.Now(ctx).UTC()})
			} else {
				_, err = query.Delete(ctx)
			}
			if err != nil {
				return models.LikeState{}, err
			}
			if err := event.Dispatch(ctx, events.LikeChanged{UserID: user.ID, TargetType: kind, TargetID: id}); err != nil {
				return models.LikeState{}, err
			}
			if target.authorID != user.ID {
				if err := event.Dispatch(ctx, events.LikeChanged{UserID: target.authorID, TargetType: kind, TargetID: id}); err != nil {
					return models.LikeState{}, err
				}
			}
		}
		return target.state(ctx)
	})
}

func findLikeTarget(ctx context.Context, kind string, id int64, lock bool) (likeTarget, error) {
	if id < 1 || (kind != "post" && kind != "comment") {
		return likeTarget{}, web.Errorf(404, "%s", lang.Text("common.content_not_found"))
	}
	postID := id
	if kind == "comment" {
		comment, err := model.Find[models.Comment](ctx, id)
		if err != nil {
			return likeTarget{}, err
		}
		postID = comment.PostID
	}
	posts := model.Query[models.Post]()
	if lock {
		posts = posts.LockForUpdate()
	}
	post, err := posts.Find(ctx, postID)
	if err != nil {
		return likeTarget{}, err
	}
	if post.Status != models.PostPublished {
		return likeTarget{}, web.Errorf(404, "%s", lang.Text("common.content_not_found"))
	}
	if kind == "post" {
		return likeTarget{table: "post_likes", column: "post_id", id: id, authorID: post.UserID}, nil
	}
	comments := models.PublicComments().WhereNull("removed_at").WhereEq("post_id", post.ID)
	if lock {
		comments = comments.LockForUpdate()
	}
	comment, err := comments.Find(ctx, id)
	if err != nil {
		return likeTarget{}, err
	}
	return likeTarget{table: "comment_likes", column: "comment_id", id: id, authorID: comment.UserID}, nil
}

func (target likeTarget) state(ctx context.Context) (models.LikeState, error) {
	var states map[int64]models.LikeState
	var err error
	if target.table == "post_likes" {
		states, err = models.PostLikeStates(ctx, []int64{target.id})
	} else {
		states, err = models.CommentLikeStates(ctx, []int64{target.id})
	}
	return states[target.id], err
}
