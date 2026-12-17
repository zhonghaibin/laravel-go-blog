package routes

import (
	"app/models"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"strconv"
)

func Channels(channel *routing.Channels) {
	channel.Private("users.{user}", func(r *web.Request, user *models.User) (bool, error) {
		return models.EmailAllowed(r, user) && strconv.FormatInt(user.ID, 10) == r.PathValue("user"), nil
	})
}
