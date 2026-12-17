package models

import (
	"context"
	"go.laravel.com/db"
	"time"
)

type PostLike struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"post_id"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	Post      *Post     `json:"-" model:"belongs_to"`
	User      *User     `json:"-" model:"belongs_to"`
}

type CommentLike struct {
	ID        int64     `json:"id"`
	CommentID int64     `json:"comment_id"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	Comment   *Comment  `json:"-" model:"belongs_to"`
	User      *User     `json:"-" model:"belongs_to"`
}

type LikeState struct {
	Count int64 `json:"likes_count"`
	Liked bool  `json:"liked"`
}

func PostLikeStates(ctx context.Context, ids []int64) (map[int64]LikeState, error) {
	return likeStates(ctx, "post_likes", "post_id", ids)
}

func CommentLikeStates(ctx context.Context, ids []int64) (map[int64]LikeState, error) {
	return likeStates(ctx, "comment_likes", "comment_id", ids)
}

func likeStates(ctx context.Context, table, column string, ids []int64) (map[int64]LikeState, error) {
	result := make(map[int64]LikeState, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var userID int64
	if user := CurrentUser(ctx); user != nil {
		userID = user.ID
	}
	rows, err := db.Table(table).WhereIn(column, ids).
		SelectRaw(column+" AS target_id, COUNT(*) AS total, COUNT(CASE WHEN user_id = ? THEN 1 END) AS own", userID).
		GroupBy(column).Get[struct {
		TargetID int64
		Total    int64
		Own      int64
	}](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.TargetID] = LikeState{Count: row.Total, Liked: row.Own > 0}
	}
	return result, nil
}
