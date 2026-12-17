package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/services"
)

func TestAlbumAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t, laraveltest.FakeDisk("local"))
	client.Get("/admin/albums").AssertRedirect("/admin/login")
	for _, path := range []string{"/admin/albums", "/admin/albums/create", "/admin/albums/1", "/admin/albums/1/photos/2"} {
		client.GetJSON(path).AssertUnauthorized()
	}
	client.PostJSON("/admin/albums", nil).AssertUnauthorized()
	member := client.ActingAs(&models.User{ID: 23, EmailVerifiedAt: new(client.Now())})
	member.GetJSON("/admin/albums").AssertForbidden()
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, user *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: user.ID, Permissions: []string{"albums.view"}}, nil
	}
	member.GetJSON("/admin/albums/create").AssertForbidden()
	member.PostJSON("/admin/albums", nil).AssertForbidden()
	member.PutJSON("/admin/albums/1", nil).AssertForbidden()
	member.DeleteJSON("/admin/albums/1", nil).AssertForbidden()
	member.PostJSON("/admin/albums/1/photos", nil).AssertForbidden()
	member.PutJSON("/admin/albums/1/photos/2", nil).AssertForbidden()
	member.DeleteJSON("/admin/albums/1/photos/2", nil).AssertForbidden()
	admin := client.ActingAs(&models.User{ID: 24, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.Get("/admin/albums/create").AssertOK().AssertInertia("Admin/AlbumEditor").AssertProp("album", nil)
	admin.PostJSON("/admin/albums", nil).AssertUnprocessable().AssertInvalid("title", "status", "version")
	admin.PostJSON("/admin/albums", map[string]any{"title": strings.Repeat("图", 121), "description": strings.Repeat("图", 1001), "status": "invalid", "sort_order": -1, "version": 1}).AssertUnprocessable().AssertInvalid("title", "description", "status", "sort_order")
	admin.PutJSON("/admin/albums/1", map[string]any{"title": "相册", "status": "published", "version": 0}).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/albums/0", nil).AssertNotFound()
	admin.DeleteJSON("/admin/albums/1", nil).AssertUnprocessable().AssertInvalid("version")
	admin.PutJSON("/admin/albums/1/photos/2", map[string]any{"is_visible": "invalid", "version": 1}).AssertUnprocessable().AssertInvalid("is_visible")
	admin.PostJSON("/admin/albums/1/photos", nil).AssertUnprocessable().AssertInvalid("photos")
	admin.WithHeader("Accept", "application/json").Upload("/admin/albums/1/photos", nil,
		webtest.File{Field: "photos[]", Name: "fake.png", Content: []byte("<svg onload='alert(1)'></svg>")}).AssertUnprocessable()
	admin.PutJSON("/admin/albums/1/photos/2", map[string]any{"caption": strings.Repeat("图", 1001), "sort_order": 10001}).AssertUnprocessable().AssertInvalid("caption", "version", "sort_order")
	client.GetJSON("/albums?search=" + strings.Repeat("x", 101)).AssertUnprocessable().AssertInvalid("search")
	client.GetJSON("/albums?page=-1").AssertUnprocessable().AssertInvalid("page")
	admin.GetJSON("/admin/albums?status=invalid").AssertUnprocessable().AssertInvalid("status")
	result := admin.GetJSON("/admin/navigation-targets?kind=static").AssertOK().JSON[struct {
		Data []models.StaticNavigation `json:"data"`
	}]()
	found := false
	for _, target := range result.Data {
		if target.Key == "albums" && target.URL == "/albums" {
			found = true
		}
	}
	if !found {
		t.Fatal("album navigation target missing")
	}
}

func TestAlbumFailedDatabaseWriteRemovesStoredFilesWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t, laraveltest.FakeDisk("local"))
	admin := client.ActingAs(&models.User{ID: 25, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.WithHeader("Accept", "application/json").Upload("/admin/albums/1/photos", nil,
		webtest.FakeImage("photos[]", "one.png", 2, 3), webtest.FakeImage("photos[]", "two.png", 3, 2)).AssertInternalServerError()
	for path, err := range storage.Use("local").Files(client.Context(), "albums") {
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("failed upload left file %s", path)
	}
	if count, err := actions.PrunePhotoFiles(client.Context()); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
