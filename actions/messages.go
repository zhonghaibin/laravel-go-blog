package actions

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/events"
	"app/lang"
	"app/models"
)

type SentMessage struct {
	Message models.Message
	Created bool
}

func SendMessage(ctx context.Context, recipientID int64, clientID, subject, body string) (SentMessage, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return SentMessage{}, auth.ErrUnauthenticated
	}
	if recipientID == actor.ID {
		return SentMessage{}, messageInputError("recipient_id", lang.Text("messages.self_recipient"))
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (SentMessage, error) {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return SentMessage{}, err
		}
		ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
		users, err := model.Query[models.User]().WhereIn("id", []int64{actor.ID, recipientID}).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return SentMessage{}, err
		}
		var sender, recipient *models.User
		for i := range users {
			if users[i].ID == actor.ID {
				sender = &users[i]
			}
			if users[i].ID == recipientID {
				recipient = &users[i]
			}
		}
		if sender == nil || !models.EmailAllowed(ctx, sender) {
			return SentMessage{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
		}
		if recipient == nil || !models.EmailAllowed(ctx, recipient) {
			return SentMessage{}, messageInputError("recipient_id", lang.Text("messages.recipient_unavailable"))
		}
		subject, body = strings.TrimSpace(subject), strings.TrimSpace(body)
		existing, err := model.Query[models.Message]().WhereEq("sender_id", sender.ID).WhereEq("client_id", clientID).First(ctx)
		if err == nil {
			if existing.RecipientID != recipientID || existing.Subject != subject || existing.Body != body || existing.SenderDeletedAt != nil {
				return SentMessage{}, web.Errorf(409, "%s", lang.Text("messages.client_id_reused"))
			}
			existing.Sender, existing.Recipient = sender, recipient
			return SentMessage{Message: existing}, nil
		}
		if !db.IsNotFound(err) {
			return SentMessage{}, err
		}
		states, err := models.MemberRelationships(ctx, sender, []models.User{*recipient})
		if err != nil {
			return SentMessage{}, err
		}
		if reason := models.MessageRestriction(ctx, sender, recipient, states[recipient.ID]); reason != "" {
			return SentMessage{}, messageInputError("recipient_id", lang.Text("social.message_"+reason))
		}
		message := models.Message{SenderID: sender.ID, RecipientID: recipientID, ClientID: clientID, Subject: subject, Body: body}
		if err := model.Create(ctx, &message); err != nil {
			return SentMessage{}, err
		}
		message.Sender, message.Recipient = sender, recipient
		if err := publishInboxChange(ctx, message, "created"); err != nil {
			return SentMessage{}, err
		}
		return SentMessage{Message: message, Created: true}, nil
	})
}

func MarkMessageRead(ctx context.Context, messageID int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		user, err := lockMessagingUser(ctx)
		if err != nil {
			return err
		}
		message, err := model.Query[models.Message]().WhereEq("recipient_id", user.ID).
			WhereNull("recipient_deleted_at").LockForUpdate().Find(ctx, messageID)
		if err != nil {
			return err
		}
		if message.ReadAt != nil {
			return nil
		}
		now := date.Now(ctx).UTC()
		if err := model.Update(ctx, &message, db.Values{"read_at": now}); err != nil {
			return err
		}
		return publishInboxChange(ctx, message, "read")
	})
}

func MarkAllMessagesRead(ctx context.Context) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		user, err := lockMessagingUser(ctx)
		if err != nil {
			return err
		}
		now := date.Now(ctx).UTC()
		senders, err := db.Table("messages").WhereEq("recipient_id", user.ID).
			WhereNull("recipient_deleted_at").WhereNull("read_at").WhereNull("sender_deleted_at").
			Select("sender_id").Distinct().Pluck[int64](ctx, "sender_id")
		if err != nil {
			return err
		}
		count, err := db.Table("messages").WhereEq("recipient_id", user.ID).WhereNull("recipient_deleted_at").WhereNull("read_at").
			Update(ctx, db.Values{"read_at": now, "updated_at": now})
		if err != nil || count == 0 {
			return err
		}
		if err := event.Dispatch(ctx, events.InboxChanged{UserID: user.ID, Action: "read_all", OccurredAt: now}); err != nil {
			return err
		}
		for _, senderID := range senders {
			if err := event.Dispatch(ctx, events.InboxChanged{UserID: senderID, Action: "read_all", OccurredAt: now}); err != nil {
				return err
			}
		}
		return nil
	})
}

func DeleteMessage(ctx context.Context, messageID int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		user, err := lockMessagingUser(ctx)
		if err != nil {
			return err
		}
		message, err := model.Query[models.Message]().WhereGroup(func(query *model.Builder[models.Message]) *model.Builder[models.Message] {
			return query.WhereEq("sender_id", user.ID).OrWhereEq("recipient_id", user.ID)
		}).LockForUpdate().Find(ctx, messageID)
		if err != nil {
			return err
		}
		now := date.Now(ctx).UTC()
		values := db.Values{}
		if message.SenderID == user.ID {
			if message.SenderDeletedAt != nil {
				return nil
			}
			values["sender_deleted_at"] = now
			message.SenderDeletedAt = &now
		} else {
			if message.RecipientDeletedAt != nil {
				return nil
			}
			values["recipient_deleted_at"] = now
			message.RecipientDeletedAt = &now
		}
		if message.SenderDeletedAt != nil && message.RecipientDeletedAt != nil {
			values["subject"], values["body"] = "", ""
		}
		if err := model.Update(ctx, &message, values); err != nil {
			return err
		}
		return event.Dispatch(ctx, events.InboxChanged{UserID: user.ID, MessageID: message.ID, Action: "deleted", OccurredAt: now})
	})
}

func lockMessagingUser(ctx context.Context) (models.User, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return models.User{}, auth.ErrUnauthenticated
	}
	settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
	if err != nil {
		return models.User{}, err
	}
	ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
	user, err := model.Query[models.User]().SharedLock().Find(ctx, actor.ID)
	if err != nil {
		return models.User{}, err
	}
	if !models.EmailAllowed(ctx, &user) {
		return models.User{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
	}
	return user, nil
}

func publishInboxChange(ctx context.Context, message models.Message, action string) error {
	now := date.Now(ctx).UTC()
	if message.RecipientDeletedAt == nil {
		if err := event.Dispatch(ctx, events.InboxChanged{UserID: message.RecipientID, MessageID: message.ID, Action: action, OccurredAt: now}); err != nil {
			return err
		}
	}
	if message.SenderDeletedAt == nil {
		return event.Dispatch(ctx, events.InboxChanged{UserID: message.SenderID, MessageID: message.ID, Action: action, OccurredAt: now})
	}
	return nil
}

func messageInputError(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
