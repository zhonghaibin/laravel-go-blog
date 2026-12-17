package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	MessagesEveryone  = "everyone"
	MessagesClosed    = "closed"
	MessagesFollowing = "following"
	MessagesMutual    = "mutual"
)

type UserFollow struct {
	ID         int64     `json:"id"`
	FollowerID int64     `json:"follower_id"`
	FollowedID int64     `json:"followed_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Follower   *User     `json:"-" model:"belongs_to"`
	Followed   *User     `json:"-" model:"belongs_to"`
}

type UserBlock struct {
	ID        int64     `json:"id"`
	BlockerID int64     `json:"blocker_id"`
	BlockedID int64     `json:"blocked_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Blocker   *User     `json:"-" model:"belongs_to"`
	Blocked   *User     `json:"-" model:"belongs_to"`
}

type MemberRelationship struct {
	Self          bool   `json:"self"`
	Following     bool   `json:"following"`
	FollowsYou    bool   `json:"follows_you"`
	Blocked       bool   `json:"blocked"`
	BlockedBy     bool   `json:"-"`
	CanFollow     bool   `json:"can_follow"`
	CanMessage    bool   `json:"can_message"`
	MessageReason string `json:"message_reason"`
}

type ConnectionCounts struct {
	Following int `json:"following"`
	Followers int `json:"followers"`
	Blocked   int `json:"blocked"`
}

type ConnectedMember struct {
	ID           int64              `json:"id"`
	Name         string             `json:"name"`
	AvatarURL    string             `json:"avatar_url"`
	Bio          string             `json:"bio"`
	Relationship MemberRelationship `json:"relationship"`
}

func MessageRestriction(ctx context.Context, sender *User, recipient *User, relation MemberRelationship) string {
	if sender == nil {
		return "login"
	}
	if recipient == nil {
		return "unavailable"
	}
	if sender.ID == recipient.ID {
		return "self"
	}
	if !EmailAllowed(ctx, sender) {
		return "verification"
	}
	if !EmailAllowed(ctx, recipient) || relation.Blocked || relation.BlockedBy {
		return "unavailable"
	}
	switch recipient.MessagePrivacy {
	case "", MessagesEveryone:
		return ""
	case MessagesFollowing:
		if relation.FollowsYou {
			return ""
		}
		return "following"
	case MessagesMutual:
		if relation.Following && relation.FollowsYou {
			return ""
		}
		return "mutual"
	default:
		return "closed"
	}
}

func (relation MemberRelationship) ForUsers(ctx context.Context, viewer *User, member User) MemberRelationship {
	relation.Self = viewer != nil && viewer.ID == member.ID
	relation.CanFollow = viewer != nil && !relation.Self && !relation.Blocked && !relation.BlockedBy && EmailAllowed(ctx, viewer)
	relation.MessageReason = MessageRestriction(ctx, viewer, &member, relation)
	relation.CanMessage = relation.MessageReason == ""
	return relation
}

func MemberRelationships(ctx context.Context, viewer *User, members []User) (map[int64]MemberRelationship, error) {
	states := make(map[int64]MemberRelationship, len(members))
	ids := make([]int64, 0, len(members))
	for _, member := range members {
		states[member.ID] = MemberRelationship{}
		if viewer != nil && member.ID != viewer.ID {
			ids = append(ids, member.ID)
		}
	}
	if len(ids) > 0 {
		follows, err := model.Query[UserFollow]().WhereGroup(func(q *model.Builder[UserFollow]) *model.Builder[UserFollow] {
			return q.WhereGroup(func(q *model.Builder[UserFollow]) *model.Builder[UserFollow] {
				return q.WhereEq("follower_id", viewer.ID).WhereIn("followed_id", ids)
			}).OrWhereGroup(func(q *model.Builder[UserFollow]) *model.Builder[UserFollow] {
				return q.WhereEq("followed_id", viewer.ID).WhereIn("follower_id", ids)
			})
		}).Get(db.Writer(ctx))
		if err != nil {
			return nil, err
		}
		for _, follow := range follows {
			id := follow.FollowedID
			if follow.FollowedID == viewer.ID {
				id = follow.FollowerID
			}
			state := states[id]
			if follow.FollowerID == viewer.ID {
				state.Following = true
			} else {
				state.FollowsYou = true
			}
			states[id] = state
		}
		blocks, err := model.Query[UserBlock]().WhereGroup(func(q *model.Builder[UserBlock]) *model.Builder[UserBlock] {
			return q.WhereGroup(func(q *model.Builder[UserBlock]) *model.Builder[UserBlock] {
				return q.WhereEq("blocker_id", viewer.ID).WhereIn("blocked_id", ids)
			}).OrWhereGroup(func(q *model.Builder[UserBlock]) *model.Builder[UserBlock] {
				return q.WhereEq("blocked_id", viewer.ID).WhereIn("blocker_id", ids)
			})
		}).Get(db.Writer(ctx))
		if err != nil {
			return nil, err
		}
		for _, block := range blocks {
			id := block.BlockedID
			if block.BlockedID == viewer.ID {
				id = block.BlockerID
			}
			state := states[id]
			if block.BlockerID == viewer.ID {
				state.Blocked = true
			} else {
				state.BlockedBy = true
			}
			states[id] = state
		}
	}
	for _, member := range members {
		states[member.ID] = states[member.ID].ForUsers(ctx, viewer, member)
	}
	return states, nil
}

func CountConnections(ctx context.Context, userID int64) (ConnectionCounts, error) {
	var counts ConnectionCounts
	var err error
	counts.Following, err = model.Query[UserFollow]().WhereEq("follower_id", userID).Count(db.Writer(ctx))
	if err != nil {
		return counts, err
	}
	counts.Followers, err = model.Query[UserFollow]().WhereEq("followed_id", userID).Count(db.Writer(ctx))
	if err != nil {
		return counts, err
	}
	counts.Blocked, err = model.Query[UserBlock]().WhereEq("blocker_id", userID).Count(db.Writer(ctx))
	return counts, err
}
