package models

import (
	"testing"
	"time"
)

func TestMessagePrivacyUsesRecipientFollowingDirectionAndBlocks(t *testing.T) {
	ctx := WithEmailVerification(t.Context(), false)
	sender := &User{ID: 10}
	for _, test := range []struct {
		name, privacy string
		relation      MemberRelationship
		want          string
	}{
		{"everyone", MessagesEveryone, MemberRelationship{}, ""},
		{"closed", MessagesClosed, MemberRelationship{Following: true, FollowsYou: true}, "closed"},
		{"following-no-edges", MessagesFollowing, MemberRelationship{}, "following"},
		{"following-sender-follows-only", MessagesFollowing, MemberRelationship{Following: true}, "following"},
		{"following-recipient-follows", MessagesFollowing, MemberRelationship{FollowsYou: true}, ""},
		{"following-mutual", MessagesFollowing, MemberRelationship{Following: true, FollowsYou: true}, ""},
		{"mutual-no-edges", MessagesMutual, MemberRelationship{}, "mutual"},
		{"mutual-sender-follows-only", MessagesMutual, MemberRelationship{Following: true}, "mutual"},
		{"mutual-recipient-follows-only", MessagesMutual, MemberRelationship{FollowsYou: true}, "mutual"},
		{"mutual-both-directions", MessagesMutual, MemberRelationship{Following: true, FollowsYou: true}, ""},
		{"unknown-fails-closed", "unknown", MemberRelationship{Following: true, FollowsYou: true}, "closed"},
		{"own-block", MessagesEveryone, MemberRelationship{Blocked: true}, "unavailable"},
		{"other-block", MessagesEveryone, MemberRelationship{BlockedBy: true}, "unavailable"},
		{"block-overrides-mutual", MessagesMutual, MemberRelationship{Following: true, FollowsYou: true, BlockedBy: true}, "unavailable"},
	} {
		t.Run(test.name, func(t *testing.T) {
			recipient := &User{ID: 20, MessagePrivacy: test.privacy}
			if got := MessageRestriction(ctx, sender, recipient, test.relation); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestRelationshipsRespectVerificationAndSelfPrivacy(t *testing.T) {
	ctx := WithEmailVerification(t.Context(), true)
	verified := &User{ID: 10, EmailVerifiedAt: new(time.Time)}
	recipient := User{ID: 20, EmailVerifiedAt: new(time.Time)}
	if got := MessageRestriction(ctx, nil, &recipient, MemberRelationship{}); got != "login" {
		t.Fatal(got)
	}
	if got := MessageRestriction(ctx, verified, verified, MemberRelationship{}); got != "self" {
		t.Fatal(got)
	}
	if got := MessageRestriction(ctx, &User{ID: 10}, &recipient, MemberRelationship{}); got != "verification" {
		t.Fatal(got)
	}
	if got := MessageRestriction(ctx, verified, &User{ID: 20}, MemberRelationship{}); got != "unavailable" {
		t.Fatal(got)
	}
	state := (MemberRelationship{BlockedBy: true}).ForUsers(ctx, verified, recipient)
	if state.CanFollow || state.CanMessage || state.MessageReason != "unavailable" {
		t.Fatalf("%+v", state)
	}
	state = (MemberRelationship{}).ForUsers(ctx, verified, *verified)
	if !state.Self || state.CanFollow || state.CanMessage {
		t.Fatalf("%+v", state)
	}
	states, err := MemberRelationships(ctx, nil, []User{recipient})
	if err != nil || states[recipient.ID].MessageReason != "login" {
		t.Fatal(states, err)
	}
}
