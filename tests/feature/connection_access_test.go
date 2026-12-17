package feature_test

import (
	"strings"
	"testing"

	"app/models"
)

func TestConnectionAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	for _, path := range []string{"/account/connections", "/account/privacy", "/account/message-recipients/2"} {
		client.GetJSON(path).AssertUnauthorized()
	}
	for _, path := range []string{"/members/2/follow", "/members/2/block"} {
		client.PostJSON(path, nil).AssertUnauthorized()
		client.DeleteJSON(path, nil).AssertUnauthorized()
	}
	client.PutJSON("/account/privacy", map[string]any{}).AssertUnauthorized()
	member := client.ActingAs(&models.User{ID: 42, EmailVerifiedAt: new(client.Now()), MessagePrivacy: models.MessagesMutual, PrivacyVersion: 3})
	member.GetJSON("/account/privacy").AssertOK().AssertJSONPath("privacy.message_privacy", "mutual").
		AssertJSONPath("privacy.version", 3).AssertJSONMissingPath("email").AssertJSONMissingPath("password")
	member.Get("/account/privacy").AssertOK().AssertInertia("Account/Privacy").AssertTitle("私信隐私 · 日常随笔")
	member.PutJSON("/account/privacy", map[string]any{"message_privacy": "invalid", "version": 1}).AssertUnprocessable().AssertInvalid("message_privacy")
	member.PutJSON("/account/privacy", map[string]any{"message_privacy": "closed", "version": 0}).AssertUnprocessable().AssertInvalid("version")
	member.PutJSON("/account/privacy", map[string]any{"message_privacy": "closed"}).AssertUnprocessable().AssertInvalid("version")
	member.GetJSON("/account/connections?tab=invalid").AssertUnprocessable().AssertInvalid("tab")
	member.GetJSON("/account/connections?search=" + strings.Repeat("x", 101)).AssertUnprocessable().AssertInvalid("search")
	member.PostJSON("/members/42/follow", nil).AssertUnprocessable()
	member.PostJSON("/members/42/block", nil).AssertUnprocessable()
	member.PostJSON("/members/invalid/follow", nil).AssertNotFound()
	member.DeleteJSON("/members/invalid/block", nil).AssertNotFound()
	pending := client.ActingAs(&models.User{ID: 43, MessagePrivacy: "closed", PrivacyVersion: 2})
	pending.GetJSON("/account/privacy").AssertOK().AssertJSONPath("privacy.message_privacy", "closed")
	pending.PostJSON("/members/44/follow", nil).AssertForbidden()
}
