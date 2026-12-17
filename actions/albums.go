package actions

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/support/media"
)

type AlbumInput struct {
	Title       string
	Description string
	Status      string
	SortOrder   int
	Version     int64
}

type PhotoInput struct {
	Title     string
	AltText   string
	Caption   string
	SortOrder int
	IsVisible bool
	Version   int64
}

func SaveAlbum(ctx context.Context, id int64, input AlbumInput) (models.Album, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.Album, error) {
		if err := lockAlbumAuthority(ctx); err != nil {
			return models.Album{}, err
		}
		album := models.Album{Version: 1}
		if id != 0 {
			var err error
			album, err = model.Query[models.Album]().LockForUpdate().Find(ctx, id)
			if err != nil {
				return album, err
			}
			if album.Version != input.Version {
				return album, albumConflict()
			}
			album.Version++
		}
		album.Title, album.Description, album.Status, album.SortOrder = strings.TrimSpace(input.Title), strings.TrimSpace(input.Description), input.Status, input.SortOrder
		if album.Title == "" {
			return album, &web.InputError{Fields: validation.Errors{{Field: "title", Messages: []string{lang.Text("albums.title_required")}}}}
		}
		var err error
		if id == 0 {
			err = model.Create(ctx, &album)
		} else {
			err = model.Save(ctx, &album)
		}
		return album.ForDisplay(), err
	})
}

func DeleteAlbum(ctx context.Context, id, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if err := lockAlbumAuthority(ctx); err != nil {
			return err
		}
		album, err := model.Query[models.Album]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if album.Version != version {
			return albumConflict()
		}
		paths, err := db.Table("photos").WhereEq("album_id", album.ID).Pluck[string](ctx, "path")
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &album); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error { return deletePhotoFiles(ctx, paths) })
	})
}

func UploadAlbumPhotos(ctx context.Context, albumID int64, uploads []*web.Upload) ([]models.Photo, error) {
	if err := auth.Authorize(ctx, models.AdminPermissionRequired("albums.manage")); err != nil {
		return nil, err
	}
	if len(uploads) < 1 || len(uploads) > 8 {
		return nil, invalidPhotos(lang.Text("albums.upload_count"))
	}
	images := make([]media.Image, 0, len(uploads))
	for _, upload := range uploads {
		if upload == nil {
			return nil, invalidPhotos(lang.Text("albums.image_invalid"))
		}
		file, err := upload.Open()
		if err != nil {
			return nil, err
		}
		image, err := media.ReadImage(file)
		file.Close()
		if err != nil {
			return nil, invalidPhotos(err.Error())
		}
		images = append(images, image)
	}
	candidates := make([]models.Photo, 0, len(images))
	paths := make([]string, 0, len(images))
	for _, image := range images {
		path := "albums/" + str.Random(40) + "." + image.Extension
		paths = append(paths, path)
		if err := storage.Use("local").Put(ctx, path, image.Data); err != nil {
			return nil, errors.Join(err, deletePhotoFiles(context.WithoutCancel(ctx), paths))
		}
		candidates = append(candidates, models.Photo{AlbumID: albumID, Path: path, MimeType: image.MimeType, Size: int64(len(image.Data)), Width: image.Width, Height: image.Height, IsVisible: true, Version: 1})
	}
	photos, err := db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) ([]models.Photo, error) {
		if err := lockAlbumAuthority(ctx); err != nil {
			return nil, err
		}
		if _, err := model.Query[models.Album]().LockForUpdate().Find(ctx, albumID); err != nil {
			return nil, err
		}
		result := make([]models.Photo, 0, len(candidates))
		for _, photo := range candidates {
			if err := model.Create(ctx, &photo); err != nil {
				return nil, err
			}
			result = append(result, photo.ForAdministration())
		}
		if err := touchAlbum(ctx, albumID); err != nil {
			return nil, err
		}
		return result, nil
	})
	if err != nil {
		return nil, errors.Join(err, deletePhotoFiles(context.WithoutCancel(ctx), paths))
	}
	return photos, nil
}

func SavePhoto(ctx context.Context, albumID, id int64, input PhotoInput) (models.Photo, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.Photo, error) {
		if err := lockAlbumAuthority(ctx); err != nil {
			return models.Photo{}, err
		}
		if _, err := model.Query[models.Album]().LockForUpdate().Find(ctx, albumID); err != nil {
			return models.Photo{}, err
		}
		photo, err := model.Query[models.Photo]().WhereEq("album_id", albumID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return photo, err
		}
		if photo.Version != input.Version {
			return photo, albumConflict()
		}
		if err := model.Update(ctx, &photo, db.Values{"title": strings.TrimSpace(input.Title), "alt_text": strings.TrimSpace(input.AltText), "caption": strings.TrimSpace(input.Caption), "sort_order": input.SortOrder, "is_visible": input.IsVisible, "version": photo.Version + 1}); err != nil {
			return photo, err
		}
		return photo.ForAdministration(), touchAlbum(ctx, albumID)
	})
}

func DeletePhoto(ctx context.Context, albumID, id, version int64) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if err := lockAlbumAuthority(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.Album]().LockForUpdate().Find(ctx, albumID); err != nil {
			return err
		}
		photo, err := model.Query[models.Photo]().WhereEq("album_id", albumID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if photo.Version != version {
			return albumConflict()
		}
		if err := model.Delete(ctx, &photo); err != nil {
			return err
		}
		if err := touchAlbum(ctx, albumID); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error { return deletePhotoFiles(ctx, []string{photo.Path}) })
	})
}

func PrunePhotoFiles(ctx context.Context) (int, error) {
	count := 0
	for path, err := range storage.Use("local").Files(ctx, "albums") {
		if errors.Is(err, fs.ErrNotExist) {
			return count, nil
		}
		if err != nil {
			return count, err
		}
		modified, err := storage.Use("local").LastModified(ctx, path)
		if err != nil {
			return count, err
		}
		if !modified.Before(date.Now(ctx).Add(-24 * time.Hour)) {
			continue
		}
		used, err := model.Query[models.Photo]().WhereEq("path", path).Exists(db.Writer(ctx))
		if err != nil {
			return count, err
		}
		if used {
			continue
		}
		if err := storage.Use("local").Delete(ctx, path); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func lockAlbumAuthority(ctx context.Context) error {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return auth.ErrUnauthenticated
	}
	settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
	if err != nil {
		return err
	}
	user, err := model.Query[models.User]().SharedLock().Find(ctx, actor.ID)
	if err != nil {
		return err
	}
	access, err := models.LoadAdminAccess(db.Writer(ctx), &user)
	if err != nil {
		return err
	}
	if (settings.RequireEmailVerification && !user.HasVerifiedEmail()) || !models.HasAdminPermission(models.WithAdminAccess(ctx, access), &user, "albums.manage") {
		return web.Errorf(403, "%s", lang.Text("admin.permissions_changed"))
	}
	return nil
}

func albumConflict() error { return web.Errorf(409, "%s", lang.Text("albums.stale")) }
func invalidPhotos(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "photos", Messages: []string{message}}}}
}
func touchAlbum(ctx context.Context, id int64) error {
	_, err := db.Table("albums").WhereEq("id", id).Update(ctx, db.Values{"updated_at": date.Now(ctx)})
	return err
}
func deletePhotoFiles(ctx context.Context, paths []string) error {
	var failures []error
	for _, path := range paths {
		if err := storage.Use("local").Delete(ctx, path); err != nil {
			failures = append(failures, fmt.Errorf("delete photo file %s: %w", path, err))
		}
	}
	return errors.Join(failures...)
}
