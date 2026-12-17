package models_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"

	"app/models"
)

func TestAuthorAndAdministratorCanChangeAPost(t *testing.T) {
	post := models.Post{UserID: 12}

	for name, ability := range map[string]auth.Ability[models.User]{
		"update": models.UpdatePost(&post),
		"delete": models.DeletePost(&post),
	} {
		t.Run(name, func(t *testing.T) {
			if err := ability(context.Background(), &models.User{ID: post.UserID}); err != nil {
				t.Fatalf("author denied: %v", err)
			}
			if err := ability(context.Background(), &models.User{ID: 34, IsAdmin: true}); err != nil {
				t.Fatalf("administrator denied: %v", err)
			}
			if err := ability(context.Background(), &models.User{ID: 34}); err == nil {
				t.Fatal("another user was allowed to change the post")
			}
		})
	}
}
