package userfollows

import (
	"app/actions"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response   { return change(r, true) }
func Destroy(r *web.Request) *web.Response { return change(r, false) }

func change(r *web.Request, following bool) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	state, err := actions.SetUserFollow(r, id, following)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"relationship": state})
}
