package models

import (
	"encoding/json/v2"
	"strings"
	"testing"
	"time"
)

func TestCommentPrivacyAndRemoval(t *testing.T) {
	now := time.Now()
	comment := Comment{ID: 5, UserID: 7, Body: "private removed text", RemovedAt: &now,
		User: &User{ID: 7, Name: "读者", Email: "private@example.com", Password: "secret-hash", IsAdmin: true}}
	view := comment.ForReading()
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private removed text", "private@example.com", "secret-hash", "is_admin", "password"} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("public comment leaked %s", secret)
		}
	}
	if view.Body != "" || view.Author.Name != "读者" || view.RemovedAt == nil {
		t.Fatalf("invalid tombstone: %#v", view)
	}
}

func TestCommentOwnershipAndModerationAreSeparate(t *testing.T) {
	owner, other, admin := User{ID: 3}, User{ID: 4}, User{ID: 5, IsAdmin: true}
	comment := Comment{UserID: owner.ID}
	if err := UpdateComment(&comment)(t.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	if UpdateComment(&comment)(t.Context(), &other) == nil || UpdateComment(&comment)(t.Context(), &admin) == nil {
		t.Fatal("another user may rewrite a comment")
	}
	if err := DeleteComment(&comment)(t.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	if DeleteComment(&comment)(t.Context(), &other) == nil {
		t.Fatal("another user may delete a comment")
	}
	now := time.Now()
	comment.RemovedAt = &now
	if UpdateComment(&comment)(t.Context(), &owner) == nil {
		t.Fatal("removed comment may be edited")
	}
}
