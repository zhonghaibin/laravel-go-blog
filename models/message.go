package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lang"
)

type Message struct {
	ID                 int64      `json:"id"`
	SenderID           int64      `json:"sender_id"`
	RecipientID        int64      `json:"recipient_id"`
	ClientID           string     `json:"-"`
	Subject            string     `json:"subject"`
	Body               string     `json:"body"`
	ReadAt             *time.Time `json:"read_at"`
	SenderDeletedAt    *time.Time `json:"-"`
	RecipientDeletedAt *time.Time `json:"-"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	Sender             *User      `json:"-" model:"belongs_to"`
	Recipient          *User      `json:"-" model:"belongs_to"`
}

type MessageView struct {
	ID        int64        `json:"id"`
	Subject   string       `json:"subject"`
	Body      string       `json:"body"`
	Sender    PublicMember `json:"sender"`
	Recipient PublicMember `json:"recipient"`
	ReadAt    *time.Time   `json:"read_at"`
	CreatedAt time.Time    `json:"created_at"`
}

func (message Message) ForReading() MessageView {
	sender := PublicMember{ID: message.SenderID, Name: lang.Text("common.deleted_user")}
	recipient := PublicMember{ID: message.RecipientID, Name: lang.Text("common.deleted_user")}
	if message.Sender != nil {
		sender.Name, sender.AvatarURL = message.Sender.Name, message.Sender.AvatarURL
	}
	if message.Recipient != nil {
		recipient.Name, recipient.AvatarURL = message.Recipient.Name, message.Recipient.AvatarURL
	}
	return MessageView{ID: message.ID, Subject: message.Subject, Body: message.Body, Sender: sender, Recipient: recipient, ReadAt: message.ReadAt, CreatedAt: message.CreatedAt}
}

func ReadMessage(message *Message) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if message.SenderID == user.ID && message.SenderDeletedAt == nil {
			return nil
		}
		if message.RecipientID == user.ID && message.RecipientDeletedAt == nil {
			return nil
		}
		return web.Errorf(404, "%s", lang.Text("messages.not_found"))
	}
}

func VisibleMessages(userID int64) *model.Builder[Message] {
	return model.Query[Message]().WhereGroup(func(query *model.Builder[Message]) *model.Builder[Message] {
		return query.WhereGroup(func(query *model.Builder[Message]) *model.Builder[Message] {
			return query.WhereEq("sender_id", userID).WhereNull("sender_deleted_at")
		}).OrWhereGroup(func(query *model.Builder[Message]) *model.Builder[Message] {
			return query.WhereEq("recipient_id", userID).WhereNull("recipient_deleted_at")
		})
	})
}
