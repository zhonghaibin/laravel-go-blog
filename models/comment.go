package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
)

const (
	CommentPending  = "pending"
	CommentApproved = "approved"
	CommentRejected = "rejected"
)

type Comment struct {
	LikesCount  int64      `json:"likes_count" db:"-"`
	Liked       bool       `json:"liked" db:"-"`
	ID          int64      `json:"id"`
	PostID      int64      `json:"post_id"`
	UserID      int64      `json:"user_id"`
	ParentID    *int64     `json:"parent_id"`
	Body        string     `json:"body"`
	Status      string     `json:"status" db:",default"`
	Version     int64      `json:"version" db:",default"`
	ModeratedBy *int64     `json:"-"`
	ModeratedAt *time.Time `json:"-"`
	RemovedAt   *time.Time `json:"removed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	User        *User      `json:"-" model:"belongs_to"`
	Post        *Post      `json:"-" model:"belongs_to"`
}

type PublicMember struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type CommentView struct {
	LikesCount int64        `json:"likes_count"`
	Liked      bool         `json:"liked"`
	ID         int64        `json:"id"`
	PostID     int64        `json:"post_id"`
	ParentID   *int64       `json:"parent_id"`
	Body       string       `json:"body"`
	Status     string       `json:"status"`
	Version    int64        `json:"version"`
	RemovedAt  *time.Time   `json:"removed_at"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
	Author     PublicMember `json:"author"`
}

func (comment Comment) ForReading() CommentView {
	body := comment.Body
	if comment.RemovedAt != nil {
		body = ""
	}
	author := PublicMember{ID: comment.UserID, Name: lang.Text("common.deleted_user")}
	if comment.User != nil {
		author.Name, author.AvatarURL = comment.User.Name, comment.User.AvatarURL
	}
	return CommentView{
		LikesCount: comment.LikesCount, Liked: comment.Liked,
		ID: comment.ID, PostID: comment.PostID, ParentID: comment.ParentID,
		Body: body, Status: comment.Status, Version: comment.Version,
		RemovedAt: comment.RemovedAt, CreatedAt: comment.CreatedAt, UpdatedAt: comment.UpdatedAt,
		Author: author,
	}
}

func PublicComments() *model.Builder[Comment] {
	parents := db.Table("comments").Select("id").WhereEq("status", CommentApproved)
	return model.Query[Comment]().WhereEq("status", CommentApproved).
		WhereGroup(func(query *model.Builder[Comment]) *model.Builder[Comment] {
			return query.WhereNull("parent_id").OrWhereGroup(func(query *model.Builder[Comment]) *model.Builder[Comment] {
				return query.WhereIn("parent_id", parents)
			})
		})
}

func UpdateComment(comment *Comment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return auth.Allow(user.ID == comment.UserID && comment.RemovedAt == nil)
	}
}

func DeleteComment(comment *Comment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return auth.Allow(HasAdminPermission(ctx, user, "comments.manage") || user.ID == comment.UserID)
	}
}

func PublicCommentCounts(ctx context.Context, postIDs []int64) (map[int64]int64, error) {
	counts := make(map[int64]int64, len(postIDs))
	if len(postIDs) == 0 {
		return counts, nil
	}
	rows, err := PublicComments().WhereIn("post_id", postIDs).WhereNull("removed_at").Select("post_id").
		SelectRaw("COUNT(*) AS total").GroupBy("post_id").Get[struct {
		PostID int64
		Total  int64
	}](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.PostID] = row.Total
	}
	return counts, nil
}
