package userblocks

import (
	"app/actions"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response   { return change(r, true) }
func Destroy(r *web.Request) *web.Response { return change(r, false) }

func change(r *web.Request, blocked bool) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	state, err := actions.SetUserBlock(r, id, blocked)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"relationship": state})
}
