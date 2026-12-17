package photofiles

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	public := db.Table("albums").Select("id").WhereEq("status", models.AlbumPublished)
	photo, err := model.Query[models.Photo]().WhereEq("is_visible", true).WhereIn("album_id", public).FromRoute(r.WithContext(db.Writer(r)), "photo")
	if err != nil {
		return web.Fail(err)
	}
	return web.DiskFile(storage.Use("local"), photo.Path).WithHeader("Content-Type", photo.MimeType).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Robots-Tag", "noindex")
}
