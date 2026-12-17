package likes

import (
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
)

func Show(r *web.Request) *web.Response {
	kind, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	state, err := actions.GetLike(r, kind, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(state).WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response   { return set(r, true) }
func Destroy(r *web.Request) *web.Response { return set(r, false) }

func set(r *web.Request, liked bool) *web.Response {
	kind, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	state, err := actions.SetLike(r, kind, id, liked)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(state).WithHeader("Cache-Control", "private, no-store")
}

func target(r *web.Request) (string, int64, error) {
	kind := "post"
	if r.PathValue("post") == "" {
		kind = "comment"
	}
	id, err := r.PathInt(kind)
	if err != nil {
		return "", 0, err
	}
	if id < 1 {
		return "", 0, web.Errorf(404, "%s", lang.Text("common.content_not_found"))
	}
	return kind, id, nil
}
