package events

import (
	"fmt"
	"go.laravel.com/broadcast"
	"time"
)

type InboxChanged struct {
	UserID     int64     `json:"-"`
	MessageID  int64     `json:"message_id"`
	Action     string    `json:"action"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (e InboxChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}
func (InboxChanged) BroadcastAs() string { return "inbox.changed" }

type LikeChanged struct {
	UserID     int64  `json:"-"`
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
}

func (e LikeChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}
func (LikeChanged) BroadcastAs() string { return "like.changed" }
