package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
)

func TestMessagesDeliveryIdempotencyPrivacyAndReadReceipts(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	outsider := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	from, to := client.ActingAs(&sender), client.ActingAs(&recipient)
	input := map[string]any{"recipient_id": recipient.ID, "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491", "subject": "问候", "body": "私密正文", "sender_id": outsider.ID}
	sent := from.PostJSON("/account/messages", input).AssertCreated().
		AssertJSONPath("sender.id", sender.ID).AssertJSONPath("recipient.id", recipient.ID).
		AssertJSONMissingPath("sender.email").AssertJSONMissingPath("recipient.email").AssertJSONMissingPath("client_id").JSON[models.MessageView]()
	path := fmt.Sprintf("/account/messages/%d", sent.ID)
	from.PostJSON("/account/messages", input).AssertOK().AssertJSONPath("id", sent.ID)
	broadcasts.AssertBroadcastedTimes[events.InboxChanged](2)
	broadcasts.AssertBroadcasted(func(e events.InboxChanged, b broadcasttest.Broadcast) bool {
		return e.UserID == recipient.ID && b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", recipient.ID)) && b.Queued && b.Payload()["body"] == nil
	})
	input["body"] = "修改后不能复用发送请求"
	from.PostJSON("/account/messages", input).AssertConflict()
	client.AssertDatabaseCount("messages", 1)
	from.GetJSON("/account/messages?folder=sent").AssertOK().AssertJSONPath("messages.total", 1)
	to.GetJSON("/account/messages?status=unread").AssertOK().AssertJSONPath("messages.total", 1).AssertJSONPath("unread_count", 1)
	to.GetJSON(path).AssertOK().AssertJSONPath("body", "私密正文").AssertJSONPath("read_at", nil)
	to.GetJSON("/account/unread-messages").AssertOK().AssertJSONPath("unread_count", 1)
	other := client.ActingAs(&outsider)
	other.GetJSON(path).AssertNotFound()
	other.DeleteJSON(path).AssertNotFound()
	other.PutJSON(path+"/read", nil).AssertNotFound()
	from.PutJSON(path+"/read", nil).AssertNotFound()
	to.PutJSON(path+"/read", nil).AssertNoContent()
	client.Travel(time.Hour)
	to.PutJSON(path+"/read", nil).AssertNoContent()
	broadcasts.AssertBroadcastedTimes[events.InboxChanged](4)
	to.GetJSON("/account/unread-messages").AssertOK().AssertJSONPath("unread_count", 0)
	from.GetJSON("/account/messages?folder=sent&status=read").AssertOK().AssertJSONPath("messages.total", 1)
	client.AssertDatabaseHas("messages", db.Values{"id": sent.ID, "read_at": client.Now().Add(-time.Hour)})
}

func TestMessagesIndependentDeletionClearsContentAndKeepsRequestKey(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	message := client.Create(factories.Message.For("sender", sender).For("recipient", recipient))
	from, to := client.ActingAs(&sender), client.ActingAs(&recipient)
	path := fmt.Sprintf("/account/messages/%d", message.ID)
	from.DeleteJSON(path).AssertNoContent()
	from.DeleteJSON(path).AssertNoContent()
	from.GetJSON(path).AssertNotFound()
	to.GetJSON(path).AssertOK().AssertJSONPath("body", message.Body)
	to.DeleteJSON(path).AssertNoContent()
	to.GetJSON(path).AssertNotFound()
	to.PutJSON(path+"/read", nil).AssertNotFound()
	to.GetJSON("/account/unread-messages").AssertOK().AssertJSONPath("unread_count", 0)
	client.AssertDatabaseHas("messages", db.Values{"id": message.ID, "body": "", "subject": "", "client_id": message.ClientID})
	from.PostJSON("/account/messages", map[string]any{"recipient_id": recipient.ID, "client_id": message.ClientID, "subject": message.Subject, "body": message.Body}).AssertConflict()
	client.AssertDatabaseCount("messages", 1)
}

func TestMessageFiltersPaginationAndReadAll(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	unread := client.CreateMany(22, factories.Message.For("sender", sender).For("recipient", recipient), func(message *models.Message) { message.Subject = "可检索标题" })
	readAt := client.Now().Add(-time.Hour)
	read := client.Create(factories.Message.For("sender", sender).For("recipient", recipient), func(message *models.Message) { message.ReadAt = &readAt })
	hidden := client.Create(factories.Message.For("sender", sender).For("recipient", recipient), func(message *models.Message) { message.RecipientDeletedAt = new(client.Now()) })
	outgoing := client.Create(factories.Message.For("sender", recipient).For("recipient", sender))
	to := client.ActingAs(&recipient)
	to.GetJSON("/account/messages?search=可检索标题").AssertOK().AssertJSONCount("messages.data", 20).
		AssertJSONPath("messages.data.0.id", unread[21].ID).AssertJSONPath("messages.total", 22).AssertJSONPath("unread_count", 22)
	to.GetJSON("/account/messages?search=可检索标题&page=2").AssertOK().AssertJSONCount("messages.data", 2).AssertJSONPath("messages.data.0.id", unread[1].ID)
	to.PostJSON("/account/message-reads", nil).AssertNoContent()
	to.PostJSON("/account/message-reads", nil).AssertNoContent()
	broadcasts.AssertBroadcastedTimes[events.InboxChanged](2)
	to.GetJSON("/account/messages?status=unread").AssertOK().AssertJSONPath("messages.total", 0).AssertJSONPath("unread_count", 0)
	client.AssertDatabaseHas("messages", db.Values{"id": read.ID, "read_at": readAt}).
		AssertDatabaseHas("messages", db.Values{"id": hidden.ID, "read_at": nil}).
		AssertDatabaseHas("messages", db.Values{"id": outgoing.ID, "read_at": nil})
}

func TestMessagesRejectUnavailableRecipients(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User.State(factories.Unverified))
	client.ActingAs(&sender).PostJSON("/account/messages", map[string]any{"recipient_id": recipient.ID, "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491", "body": "你好"}).AssertUnprocessable().AssertInvalid("recipient_id")
	client.AssertDatabaseEmpty("messages")
	broadcasts.AssertNothingBroadcasted()
}

func TestSocialWritesRollBackWithoutBroadcasts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", recipient))
	rollback := errors.New("abort social changes")
	err := db.Transaction(client.ActingAs(&sender).Context(), func(ctx context.Context) error {
		if _, err := actions.SendMessage(ctx, recipient.ID, "8baae523-c323-48ae-bff4-408c3d5b8491", "标题", "内容"); err != nil {
			return err
		}
		if _, err := actions.SetLike(ctx, "post", post.ID, true); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("unexpected rollback: %v", err)
	}
	client.AssertDatabaseEmpty("messages").AssertDatabaseEmpty("post_likes")
	broadcasts.AssertNothingBroadcasted()
}
