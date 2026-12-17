package messagereads

import (
	"app/actions"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MarkMessageRead(r, id); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Store(r *web.Request) *web.Response {
	if err := actions.MarkAllMessagesRead(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
