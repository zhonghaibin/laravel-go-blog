package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	AlbumDraft     = "draft"
	AlbumPublished = "published"
)

type Album struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description" db:",default"`
	Status      string    `json:"status" db:",default"`
	SortOrder   int       `json:"sort_order" db:",default"`
	Version     int64     `json:"version" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	PhotosCount int64     `json:"photos_count" db:"-"`
	CoverURL    string    `json:"cover_url" db:"-"`
	URL         string    `json:"url" db:"-"`
}

type Photo struct {
	ID        int64     `json:"id"`
	AlbumID   int64     `json:"album_id"`
	Title     string    `json:"title" db:",default"`
	AltText   string    `json:"alt_text" db:",default"`
	Caption   string    `json:"caption" db:",default"`
	Path      string    `json:"-"`
	MimeType  string    `json:"mime_type"`
	Size      int64     `json:"size"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	SortOrder int       `json:"sort_order" db:",default"`
	IsVisible bool      `json:"is_visible" db:",default"`
	Version   int64     `json:"version" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	URL       string    `json:"url" db:"-"`
	Album     *Album    `json:"-" model:"belongs_to"`
}

func (album Album) Path() string      { return "/albums/" + strconv.FormatInt(album.ID, 10) }
func (album Album) ForDisplay() Album { album.URL = album.Path(); return album }
func (photo Photo) ForDisplay() Photo {
	photo.URL = "/media/photos/" + strconv.FormatInt(photo.ID, 10)
	return photo
}

func (photo Photo) ForAdministration() Photo {
	photo.URL = "/admin/albums/" + strconv.FormatInt(photo.AlbumID, 10) + "/photos/" + strconv.FormatInt(photo.ID, 10)
	return photo
}

func LoadAlbumSummaries(ctx context.Context, albums []Album, includeHidden bool) error {
	if len(albums) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(albums))
	for _, album := range albums {
		ids = append(ids, album.ID)
	}
	query := db.Table("photos").WhereIn("album_id", ids)
	if !includeHidden {
		query = query.WhereEq("is_visible", true)
	}
	counts, err := query.Select("album_id").SelectRaw("COUNT(*) AS total").GroupBy("album_id").Get[struct {
		AlbumID int64
		Total   int64
	}](db.Writer(ctx))
	if err != nil {
		return err
	}
	covers, err := model.Query[Photo]().WhereIn("album_id", ids).WhereEq("is_visible", true).
		WhereRaw("id = (SELECT cover.id FROM photos AS cover WHERE cover.album_id = photos.album_id AND cover.is_visible = ? ORDER BY cover.sort_order, cover.id LIMIT 1)", true).Get(db.Writer(ctx))
	if err != nil {
		return err
	}
	totals := map[int64]int64{}
	images := map[int64]string{}
	for _, count := range counts {
		totals[count.AlbumID] = count.Total
	}
	for _, cover := range covers {
		if includeHidden {
			images[cover.AlbumID] = cover.ForAdministration().URL
		} else {
			images[cover.AlbumID] = cover.ForDisplay().URL
		}
	}
	for i := range albums {
		albums[i] = albums[i].ForDisplay()
		albums[i].PhotosCount, albums[i].CoverURL = totals[albums[i].ID], images[albums[i].ID]
	}
	return nil
}
