package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAlbumPublishingPhotoVisibilityAndNavigation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	admin := client.ActingAs(&user)
	album := admin.PostJSON("/admin/albums", map[string]any{"title": "旅行", "description": "照片集", "status": "draft", "version": 1}).AssertCreated().JSON[models.Album]()
	endpoint := fmt.Sprintf("/admin/albums/%d", album.ID)
	upload := admin.WithHeader("Accept", "application/json").Upload(endpoint+"/photos", nil,
		webtest.FakeImage("photos[]", "one.png", 2, 3), webtest.FakeImage("photos[]", "two.png", 3, 2)).AssertCreated().JSON[struct {
		Photos []models.Photo `json:"photos"`
	}]()
	if len(upload.Photos) != 2 {
		t.Fatal(upload.Photos)
	}
	first := upload.Photos[0]
	if first.URL != fmt.Sprintf("%s/photos/%d", endpoint, first.ID) {
		t.Fatalf("upload returned an unusable administrator preview URL: %s", first.URL)
	}
	admin.Get(first.URL).AssertOK().AssertHeader("Content-Type", "image/png")
	publicFile := fmt.Sprintf("/media/photos/%d", first.ID)
	client.GetJSON("/albums").AssertOK().AssertJSONPath("albums.total", 0)
	client.GetJSON(album.Path()).AssertNotFound()
	client.Get(publicFile).AssertNotFound()
	admin.Get(endpoint+fmt.Sprintf("/photos/%d", first.ID)).AssertOK().AssertHeader("Content-Type", "image/png")
	admin.PutJSON(endpoint, map[string]any{"title": "旅行", "description": "照片集", "status": "published", "version": 1}).AssertOK().AssertJSONPath("version", 2)
	client.GetJSON("/albums").AssertOK().AssertJSONPath("albums.data.0.photos_count", 2).AssertJSONPath("albums.data.0.cover_url", publicFile)
	client.Get(publicFile).AssertOK().AssertHeader("Cache-Control", "private, no-store")
	client.GetJSON(album.Path()).AssertOK().AssertJSONCount("photos.data", 2).AssertJSONMissingPath("photos.data.0.path").AssertJSONMissingPath("photos.data.0.version")
	admin.PutJSON(endpoint+fmt.Sprintf("/photos/%d", first.ID), map[string]any{"title": "隐藏图片", "is_visible": false, "version": 1}).AssertOK().AssertJSONPath("url", first.URL).AssertJSONPath("version", 2)
	client.Get(publicFile).AssertNotFound()
	client.GetJSON(album.Path()).AssertOK().AssertJSONCount("photos.data", 1)
	client.GetJSON("/albums").AssertOK().AssertJSONPath("albums.data.0.photos_count", 1).
		AssertJSONPath("albums.data.0.cover_url", fmt.Sprintf("/media/photos/%d", upload.Photos[1].ID))
	admin.PostJSON("/admin/navigation", map[string]any{"label": "相册", "kind": "static", "static_key": "albums", "position": "header"}).AssertCreated()
	client.GetJSON("/navigation").AssertOK()
	admin.PutJSON(endpoint, map[string]any{"title": "旅行", "status": "draft", "version": 2}).AssertOK()
	client.GetJSON(album.Path()).AssertNotFound()
	client.Get(fmt.Sprintf("/media/photos/%d", upload.Photos[1].ID)).AssertNotFound()
}

func TestAlbumVersionsCrossAlbumIsolationAndRollback(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	album := client.Create(factories.Album)
	other := client.Create(factories.Album)
	photo := client.Create(factories.Photo.For("album", album))
	if err := storage.Use("local").Put(client.Context(), photo.Path, []byte("photo")); err != nil {
		t.Fatal(err)
	}
	admin := client.ActingAs(&user)
	endpoint := fmt.Sprintf("/admin/albums/%d", album.ID)
	admin.PutJSON(endpoint, map[string]any{"title": "更新", "status": "draft", "version": album.Version + 1}).AssertConflict()
	admin.DeleteJSON(endpoint, map[string]any{"version": album.Version + 1}).AssertConflict()
	wrong := fmt.Sprintf("/admin/albums/%d/photos/%d", other.ID, photo.ID)
	admin.PutJSON(wrong, map[string]any{"version": photo.Version, "is_visible": true}).AssertNotFound()
	admin.DeleteJSON(wrong, map[string]any{"version": photo.Version}).AssertNotFound()
	admin.PutJSON(endpoint+fmt.Sprintf("/photos/%d", photo.ID), map[string]any{"version": photo.Version + 1}).AssertConflict()
	rollback := errors.New("cancel album removal")
	err := db.Transaction(admin.Context(), func(ctx context.Context) error {
		if err := actions.DeleteAlbum(ctx, album.ID, album.Version); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.AssertModelExists(&album).AssertModelExists(&photo)
	client.Disk("local").AssertExists(photo.Path)
	admin.DeleteJSON(endpoint, map[string]any{"version": album.Version}).AssertNoContent()
	client.AssertModelMissing(&album).AssertModelMissing(&photo)
}
