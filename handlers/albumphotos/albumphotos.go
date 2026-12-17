package albumphotos

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/albums"
	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type UploadInput struct {
	Photos []*web.Upload `json:"photos"`
}

func (f *UploadInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Photos, rule.Required.Message(lang.Text("albums.upload_count")), rule.Min(1).Message(lang.Text("albums.upload_count")), rule.Max(8).Message(lang.Text("albums.upload_count")), rule.Each(rule.Image.Message(lang.Text("albums.image_invalid")), rule.Mimes("jpg", "jpeg", "png", "gif").Message(lang.Text("albums.image_invalid")), rule.Max(5120).Message(lang.Text("albums.image_size")))).Label(lang.Text("attributes.photos")).Invalid(lang.Text("validation.invalid")))
}

type Input struct {
	Title     string `json:"title"`
	AltText   string `json:"alt_text"`
	Caption   string `json:"caption"`
	SortOrder int    `json:"sort_order"`
	IsVisible bool   `json:"is_visible"`
	Version   int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(120).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.title")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.AltText, rule.Max(200).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.alt_text")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Caption, rule.Max(1000).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.caption")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.SortOrder, rule.Min(0).Message(lang.Text("validation.min.numeric")), rule.Max(10000).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("attributes.sort_order")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.IsVisible).Label(lang.Text("attributes.is_visible")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UploadInput]()
	if err != nil {
		return web.Fail(err)
	}
	albumID, err := r.PathInt("album")
	if err != nil {
		return web.Fail(err)
	}
	photos, err := actions.UploadAlbumPhotos(r, albumID, form.Photos)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.Created(map[string]any{"photos": photos})
	}
	return web.Redirect("/admin/albums/"+strconv.FormatInt(albumID, 10)).With("status", lang.Text("albums.uploaded", len(photos)))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("albums.view")); err != nil {
		return web.Fail(err)
	}
	albumID, err := r.PathInt("album")
	if err != nil {
		return web.Fail(err)
	}
	photo, err := model.Query[models.Photo]().WhereEq("album_id", albumID).FromRoute(r.WithContext(db.Writer(r)), "photo")
	if err != nil {
		return web.Fail(err)
	}
	return web.DiskFile(storage.Use("local"), photo.Path).WithHeader("Content-Type", photo.MimeType).WithHeader("Cache-Control", "private, no-store")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	albumID, err := r.PathInt("album")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("photo")
	if err != nil {
		return web.Fail(err)
	}
	photo, err := actions.SavePhoto(r, albumID, id, actions.PhotoInput(form))
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(photo)
	}
	return web.Back().With("status", lang.Text("albums.photo_saved"))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[albums.DeleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	albumID, err := r.PathInt("album")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("photo")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeletePhoto(r, albumID, id, form.Version); err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Back().With("status", lang.Text("albums.photo_deleted"))
}
