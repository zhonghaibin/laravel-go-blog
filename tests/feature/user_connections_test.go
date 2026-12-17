package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
)

func TestFollowListsAreIdempotentPrivateAndPaginated(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	other := client.Create(factories.User)
	from, to := client.ActingAs(&first), client.ActingAs(&second)
	follow := fmt.Sprintf("/members/%d/follow", second.ID)
	from.PostJSON(follow, nil).AssertOK().AssertJSONPath("relationship.following", true)
	from.PostJSON(follow, nil).AssertOK()
	client.AssertDatabaseCount("user_follows", 1)
	to.PostJSON(fmt.Sprintf("/members/%d/follow", first.ID), nil).AssertOK().AssertJSONPath("relationship.follows_you", true)
	from.GetJSON("/account/connections?tab=following").AssertOK().AssertJSONPath("members.total", 1).
		AssertJSONPath("members.data.0.id", second.ID).AssertJSONPath("members.data.0.relationship.following", true).
		AssertJSONPath("members.data.0.relationship.follows_you", true).AssertJSONMissingPath("members.data.0.email").
		AssertJSONMissingPath("members.data.0.message_privacy").AssertJSONMissingPath("members.data.0.relationship.blocked_by")
	client.ActingAs(&other).GetJSON("/account/connections?tab=following&user_id="+fmt.Sprint(first.ID)).AssertOK().AssertJSONPath("members.total", 0)
	from.GetJSON(fmt.Sprintf("/members/%d", second.ID)).AssertOK().AssertJSONPath("stats.followers", 1).AssertJSONPath("stats.following", 1).
		AssertJSONMissingPath("member.email").AssertJSONMissingPath("member.message_privacy")
	client.CreateMany(22, factories.UserFollow.For("follower", first))
	from.GetJSON("/account/connections?tab=following").AssertOK().AssertJSONCount("members.data", 20).AssertJSONPath("members.total", 23)
	from.GetJSON("/account/connections?tab=following&page=2").AssertOK().AssertJSONCount("members.data", 3)
	from.DeleteJSON(follow, nil).AssertOK().AssertJSONPath("relationship.following", false)
	from.DeleteJSON(follow, nil).AssertOK()
	from.GetJSON("/account/connections?tab=followers").AssertOK().AssertJSONPath("members.total", 1)
}

func TestMessagePrivacyFollowsRecipientDirectionAndMutualRequirement(t *testing.T) {
	for _, privacy := range []string{models.MessagesFollowing, models.MessagesMutual} {
		t.Run(privacy, func(t *testing.T) {
			client := tests.New(t)
			broadcasttest.New(client)
			sender := client.Create(factories.User)
			recipient := client.Create(factories.User, func(user *models.User) { user.MessagePrivacy = privacy })
			from, to := client.ActingAs(&sender), client.ActingAs(&recipient)
			input := map[string]any{"recipient_id": recipient.ID, "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491", "body": "你好"}
			from.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
			senderFollow := fmt.Sprintf("/members/%d/follow", recipient.ID)
			recipientFollow := fmt.Sprintf("/members/%d/follow", sender.ID)
			if privacy == models.MessagesFollowing {
				from.PostJSON(senderFollow, nil).AssertOK()
				from.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
				from.DeleteJSON(senderFollow, nil).AssertOK()
				to.PostJSON(recipientFollow, nil).AssertOK()
			} else {
				to.PostJSON(recipientFollow, nil).AssertOK()
				from.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
				from.PostJSON(senderFollow, nil).AssertOK()
			}
			from.GetJSON(fmt.Sprintf("/account/message-recipients/%d", recipient.ID)).AssertOK().
				AssertJSONPath("relationship.can_message", true).AssertJSONMissingPath("member.message_privacy")
			sent := from.PostJSON("/account/messages", input).AssertCreated().JSON[models.MessageView]()
			to.PutJSON("/account/privacy", map[string]any{"message_privacy": "closed", "version": 1}).AssertOK()
			from.PostJSON("/account/messages", input).AssertOK().AssertJSONPath("id", sent.ID)
			input["client_id"] = "6bcc90fb-50f1-4554-96e9-d8f546b0372e"
			from.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
			client.AssertDatabaseCount("messages", 1)
		})
	}
}

func TestBlockingRemovesBothFollowsAndPreventsBothMessageDirections(t *testing.T) {
	client := tests.New(t)
	broadcasttest.New(client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	from, to := client.ActingAs(&first), client.ActingAs(&second)
	firstFollow := fmt.Sprintf("/members/%d/follow", second.ID)
	secondFollow := fmt.Sprintf("/members/%d/follow", first.ID)
	firstBlock := fmt.Sprintf("/members/%d/block", second.ID)
	secondBlock := fmt.Sprintf("/members/%d/block", first.ID)
	from.PostJSON(firstFollow, nil).AssertOK()
	to.PostJSON(secondFollow, nil).AssertOK()
	input := map[string]any{"recipient_id": second.ID, "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491", "body": "历史消息"}
	old := from.PostJSON("/account/messages", input).AssertCreated().JSON[models.MessageView]()
	from.PostJSON(firstBlock, nil).AssertOK().AssertJSONPath("relationship.blocked", true).
		AssertJSONPath("relationship.following", false).AssertJSONPath("relationship.follows_you", false)
	from.PostJSON(firstBlock, nil).AssertOK()
	client.AssertDatabaseCount("user_blocks", 1).AssertDatabaseEmpty("user_follows")
	from.PostJSON(firstFollow, nil).AssertForbidden()
	to.PostJSON(secondFollow, nil).AssertForbidden()
	input["client_id"] = "6bcc90fb-50f1-4554-96e9-d8f546b0372e"
	from.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
	input["recipient_id"] = first.ID
	to.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid("recipient_id")
	to.GetJSON(fmt.Sprintf("/account/messages/%d", old.ID)).AssertOK().AssertJSONPath("body", "历史消息")
	from.GetJSON("/account/connections?tab=blocked").AssertOK().AssertJSONPath("members.data.0.id", second.ID)
	to.GetJSON("/account/connections?tab=blocked").AssertOK().AssertJSONPath("members.total", 0)
	to.PostJSON(secondBlock, nil).AssertOK()
	from.DeleteJSON(firstBlock, nil).AssertOK().AssertJSONPath("relationship.can_message", false)
	to.DeleteJSON(secondBlock, nil).AssertOK().AssertJSONPath("relationship.can_message", true)
	from.DeleteJSON(firstBlock, nil).AssertOK().AssertJSONPath("relationship.following", false)
	client.AssertDatabaseEmpty("user_blocks").AssertDatabaseEmpty("user_follows")
}

func TestPrivacyVersionConflictsAndRelationTransactionsRollback(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	from := client.ActingAs(&first)
	from.PutJSON("/account/privacy", map[string]any{"message_privacy": "closed", "version": 1, "user_id": second.ID}).AssertOK().
		AssertJSONPath("privacy.version", 2)
	from.PutJSON("/account/privacy", map[string]any{"message_privacy": "everyone", "version": 1}).AssertConflict()
	client.AssertDatabaseHas("users", db.Values{"id": first.ID, "message_privacy": "closed", "privacy_version": 2}).
		AssertDatabaseHas("users", db.Values{"id": second.ID, "message_privacy": "everyone", "privacy_version": 1})
	rollback := errors.New("abort relationship changes")
	err := db.Transaction(from.Context(), func(ctx context.Context) error {
		if _, err := actions.SetUserFollow(ctx, second.ID, true); err != nil {
			return err
		}
		if _, err := actions.SetUserBlock(ctx, second.ID, true); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("user_follows").AssertDatabaseEmpty("user_blocks")
}
