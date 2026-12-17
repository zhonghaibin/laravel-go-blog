package feature_test

import (
	"app/services"
	"context"
	"fmt"
	"strings"
	"testing"

	"app/events"
	"app/models"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/event"
	"go.laravel.com/laraveltest"
)

func TestSocialAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	unverified := client.ActingAs(&models.User{ID: 42})
	for _, path := range []string{"/account/messages", "/account/messages/123", "/account/unread-messages"} {
		client.GetJSON(path).AssertUnauthorized()
		unverified.GetJSON(path).AssertForbidden()
	}
	for _, path := range []string{"/account/messages", "/account/message-reads", "/posts/123/like", "/comments/123/like"} {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
		unverified.PostJSON(path, map[string]any{}).AssertForbidden()
	}
	for _, path := range []string{"/account/messages/123", "/posts/123/like", "/comments/123/like"} {
		client.DeleteJSON(path).AssertUnauthorized()
		unverified.DeleteJSON(path).AssertForbidden()
	}
	client.PutJSON("/account/messages/123/read", nil).AssertUnauthorized()
	unverified.PutJSON("/account/messages/123/read", nil).AssertForbidden()
	user := client.ActingAs(&models.User{ID: 43, EmailVerifiedAt: new(client.Now())})
	for i, test := range []struct {
		field string
		value any
	}{
		{"recipient_id", 0}, {"client_id", "invalid"}, {"body", "  "},
		{"body", strings.Repeat("中", 5001)}, {"body", "a\x00b"},
		{"subject", strings.Repeat("x", 101)}, {"subject", "x\x00y"},
	} {
		t.Run(fmt.Sprintf("%d_%s", i, test.field), func(t *testing.T) {
			input := map[string]any{"recipient_id": 44, "client_id": "6bcc90fb-50f1-4554-96e9-d8f546b0372e", "body": "你好"}
			input[test.field] = test.value
			user.PostJSON("/account/messages", input).AssertUnprocessable().AssertInvalid(test.field)
		})
	}
	user.PostJSON("/account/messages", map[string]any{"recipient_id": 43, "client_id": "6bcc90fb-50f1-4554-96e9-d8f546b0372e", "body": "自己"}).
		AssertUnprocessable().AssertInvalid("recipient_id")
	for field, value := range map[string]string{"folder": "all", "status": "deleted", "search": strings.Repeat("x", 101)} {
		user.GetJSON("/account/messages?" + field + "=" + value).AssertUnprocessable().AssertInvalid(field)
	}
	user.PostJSON("/posts/invalid/like", nil).AssertNotFound()
	user.DeleteJSON("/comments/0/like").AssertNotFound()
	client.GetJSON("/posts/0/like").AssertNotFound()
}

func TestSocialPrivateChannelsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "social-test", "REVERB_APP_KEY": "social-key",
		"REVERB_APP_SECRET": "test-signing-secret", "REVERB_HOST": "localhost", "REVERB_PORT": "8080", "REVERB_SCHEME": "http",
	}))
	input := map[string]any{"socket_id": "123.456", "channel_name": "private-users.42"}
	client.PostJSON("/broadcasting/auth", input).AssertForbidden()
	client.ActingAs(&models.User{ID: 42}).PostJSON("/broadcasting/auth", input).AssertForbidden()
	member := client.ActingAs(&models.User{ID: 42, EmailVerifiedAt: new(client.Now())})
	response := member.PostJSON("/broadcasting/auth", input).AssertOK().AssertHeader("Cache-Control", "private, no-store")
	payload := response.JSON[struct {
		Auth string `json:"auth"`
	}]()
	if !strings.HasPrefix(payload.Auth, "social-key:") {
		t.Fatalf("channel authorization not signed: %q", payload.Auth)
	}
	client.ActingAs(&models.User{ID: 43, IsAdmin: true, EmailVerifiedAt: new(client.Now())}).
		PostJSON("/broadcasting/auth", input).AssertForbidden()
	for _, channel := range []string{"private-users.43", "private-example-channel", "private-users.042", "users.42"} {
		member.PostJSON("/broadcasting/auth", map[string]any{"socket_id": "123.456", "channel_name": channel}).AssertForbidden()
	}
	services.From(client.Context()).LoadSiteSettings = func(context.Context) (models.SiteSetting, error) {
		return models.SiteSetting{RegistrationOpen: true, Version: 1}, nil
	}
	client.ActingAs(&models.User{ID: 42}).PostJSON("/broadcasting/auth", input).AssertOK()
	client.ActingAs(&models.User{ID: 43}).PostJSON("/broadcasting/auth", input).AssertForbidden()
}
func TestSocialBroadcastPayloadsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	broadcasts := broadcasttest.New(client)
	if err := event.Dispatch(client.Context(), events.InboxChanged{UserID: 42, MessageID: 51, Action: "created", OccurredAt: client.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := event.Dispatch(client.Context(), events.LikeChanged{UserID: 42, TargetType: "post", TargetID: 63}); err != nil {
		t.Fatal(err)
	}
	for _, message := range broadcasts.Broadcasts() {
		if len(message.Channels) != 1 || message.Channels[0] != broadcast.Private("users.42") {
			t.Fatalf("not private: %v", message.Channels)
		}
		for _, key := range []string{"UserID", "user_id", "body", "subject", "email", "password"} {
			if _, exists := message.Payload()[key]; exists {
				t.Fatalf("private field broadcast: %s", key)
			}
		}
	}
	if len(broadcasts.Named("inbox.changed")) != 1 || len(broadcasts.Named("like.changed")) != 1 {
		t.Fatal("social events missing")
	}
}
