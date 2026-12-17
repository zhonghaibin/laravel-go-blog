package unreadmessages

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	count, err := model.Query[models.Message]().WhereEq("recipient_id", models.CurrentUser(r).ID).
		WhereNull("recipient_deleted_at").WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"unread_count": count})
}
