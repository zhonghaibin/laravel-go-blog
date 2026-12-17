package actions

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type commentAccess struct {
	settings models.SiteSetting
	post     models.Post
	user     models.User
}

func CreateComment(ctx context.Context, postID int64, parentID *int64, body string) (models.Comment, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.Comment, error) {
		access, err := lockCommentAccess(ctx, postID)
		if err != nil {
			return models.Comment{}, err
		}
		if err := access.allowWriting(); err != nil {
			return models.Comment{}, err
		}
		if parentID != nil {
			parent, err := model.Query[models.Comment]().WhereEq("post_id", postID).Find(ctx, *parentID)
			if db.IsNotFound(err) {
				return models.Comment{}, invalidCommentParent()
			}
			if err != nil {
				return models.Comment{}, err
			}
			if parent.ParentID != nil || parent.Status != models.CommentApproved || parent.RemovedAt != nil {
				return models.Comment{}, invalidCommentParent()
			}
		}
		comment := models.Comment{PostID: postID, UserID: access.user.ID, ParentID: parentID,
			Body: strings.TrimSpace(body), Status: access.newStatus(), Version: 1}
		if comment.Status == models.CommentApproved && access.user.IsAdmin {
			now := date.Now(ctx)
			comment.ModeratedBy, comment.ModeratedAt = &access.user.ID, &now
		}
		if err := model.Create(ctx, &comment); err != nil {
			return models.Comment{}, err
		}
		comment.User = &access.user
		return comment, nil
	})
}

func UpdateComment(ctx context.Context, original models.Comment, body string, version int64) (models.Comment, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.Comment, error) {
		access, err := lockCommentAccess(ctx, original.PostID)
		if err != nil {
			return models.Comment{}, err
		}
		if err := access.allowWriting(); err != nil {
			return models.Comment{}, err
		}
		comment, err := model.Query[models.Comment]().LockForUpdate().Find(ctx, original.ID)
		if err != nil {
			return models.Comment{}, err
		}
		if err := models.UpdateComment(&comment)(ctx, &access.user); err != nil {
			return models.Comment{}, err
		}
		if comment.Version != version {
			return models.Comment{}, staleComment()
		}
		comment.Body, comment.Status = strings.TrimSpace(body), access.newStatus()
		comment.ModeratedBy, comment.ModeratedAt = nil, nil
		comment.Version++
		if err := model.Save(ctx, &comment); err != nil {
			return models.Comment{}, err
		}
		likes, err := models.CommentLikeStates(ctx, []int64{comment.ID})
		if err != nil {
			return models.Comment{}, err
		}
		comment.LikesCount, comment.Liked = likes[comment.ID].Count, likes[comment.ID].Liked

		comment.User = &access.user
		return comment, nil
	})
}

func DeleteComment(ctx context.Context, original models.Comment, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		access, err := lockCommentAccess(ctx, original.PostID)
		if err != nil {
			return err
		}
		comment, err := model.Query[models.Comment]().LockForUpdate().Find(ctx, original.ID)
		if err != nil {
			return err
		}
		if err := models.DeleteComment(&comment)(ctx, &access.user); err != nil {
			return err
		}
		if comment.Version != version {
			return staleComment()
		}
		if comment.RemovedAt != nil {
			return nil
		}
		now := date.Now(ctx)
		return model.Update(ctx, &comment, db.Values{
			"body": "", "removed_at": now, "version": comment.Version + 1,
		})
	})
}

func ModerateComment(ctx context.Context, original models.Comment, status string, version int64) (models.Comment, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.Comment, error) {
		access, err := lockCommentAccess(ctx, original.PostID)
		if err != nil {
			return models.Comment{}, err
		}
		accessPermissions, err := models.LoadAdminAccess(ctx, &access.user)
		if err != nil {
			return models.Comment{}, err
		}
		if !models.HasAdminPermission(models.WithAdminAccess(ctx, accessPermissions), &access.user, "comments.manage") {
			return models.Comment{}, web.Errorf(403, "%s", lang.Text("comments.moderation_forbidden"))
		}
		comment, err := model.Query[models.Comment]().LockForUpdate().Find(ctx, original.ID)
		if err != nil {
			return models.Comment{}, err
		}
		if comment.Version != version {
			return models.Comment{}, staleComment()
		}
		if comment.RemovedAt != nil {
			return models.Comment{}, web.Errorf(409, "%s", lang.Text("comments.deleted_moderation"))
		}
		if status == models.CommentApproved && comment.ParentID != nil {
			parent, err := model.Find[models.Comment](ctx, *comment.ParentID)
			if err != nil {
				return models.Comment{}, err
			}
			if parent.Status != models.CommentApproved {
				return models.Comment{}, web.Errorf(409, "%s", lang.Text("comments.parent_pending"))
			}
		}
		now := date.Now(ctx)
		comment.Status, comment.Version = status, comment.Version+1
		comment.ModeratedBy, comment.ModeratedAt = &access.user.ID, &now
		if err := model.Save(ctx, &comment); err != nil {
			return models.Comment{}, err
		}
		return comment, nil
	})
}

func lockCommentAccess(ctx context.Context, postID int64) (commentAccess, error) {
	current := models.CurrentUser(ctx)
	if current == nil {
		return commentAccess{}, auth.ErrUnauthenticated
	}
	settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
	if err != nil {
		return commentAccess{}, err
	}
	// Serializing a post's comment writes also protects parent/reply state and post deletion.
	post, err := model.Query[models.Post]().LockForUpdate().Find(ctx, postID)
	if err != nil {
		return commentAccess{}, err
	}
	user, err := model.Query[models.User]().SharedLock().Find(ctx, current.ID)
	if err != nil {
		return commentAccess{}, err
	}
	if settings.RequireEmailVerification && !user.HasVerifiedEmail() {
		return commentAccess{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
	}
	return commentAccess{settings: settings, post: post, user: user}, nil
}

func (access commentAccess) allowWriting() error {
	if access.post.Status != models.PostPublished {
		return web.Errorf(404, "%s", lang.Text("posts.not_found"))
	}
	if !access.settings.CommentsEnabled || !access.post.CommentsEnabled {
		return web.Errorf(403, "%s", lang.Text("comments.closed"))
	}
	return nil
}

func (access commentAccess) newStatus() string {
	if access.user.IsAdmin || !access.settings.CommentsRequireApproval {
		return models.CommentApproved
	}
	return models.CommentPending
}

func invalidCommentParent() error {
	return &web.InputError{Fields: validation.Errors{{Field: "parent_id", Messages: []string{lang.Text("comments.parent_invalid")}}}}
}

func staleComment() error { return web.Errorf(409, "%s", lang.Text("comments.stale")) }
