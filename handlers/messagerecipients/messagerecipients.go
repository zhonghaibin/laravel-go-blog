package messagerecipients

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](db.Writer(r), id)
	if err != nil {
		return web.Fail(err)
	}
	states, err := models.MemberRelationships(r, models.CurrentUser(r), []models.User{user})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"member": models.PublicMember{ID: user.ID, Name: user.Name, AvatarURL: user.AvatarURL}, "relationship": states[user.ID]})
}
