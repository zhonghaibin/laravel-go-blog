package messages

import (
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

type Input struct {
	RecipientID int64  `json:"recipient_id"`
	ClientID    string `json:"client_id"`
	Subject     string `json:"subject"`
	Body        string `json:"body"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RecipientID, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.recipient_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ClientID, rule.Required.Message(lang.Text("validation.required")), rule.UUID.Message(lang.Text("validation.uuid"))).Label(lang.Text("attributes.client_id")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Subject, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.subject")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Body,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(5000).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.body")).Invalid(lang.Text("validation.invalid")),
	)
}

type Filters struct {
	Folder string `json:"folder"`
	Status string `json:"status"`
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	failed, err := validation.Validate(r,
		&filters,
		rule.Field(&filters.Folder, rule.In("inbox", "sent").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.folder")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Status, rule.In("read", "unread").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Search, rule.Max(100).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.search")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	if filters.Folder == "" {
		filters.Folder = "inbox"
	}
	user := models.CurrentUser(r)
	query := model.Query[models.Message]().With("sender", "recipient")
	if filters.Folder == "sent" {
		query = query.WhereEq("sender_id", user.ID).WhereNull("sender_deleted_at")
	} else {
		query = query.WhereEq("recipient_id", user.ID).WhereNull("recipient_deleted_at")
	}
	if filters.Status == "read" {
		query = query.WhereNotNull("read_at")
	}
	if filters.Status == "unread" {
		query = query.WhereNull("read_at")
	}
	if filters.Search != "" {
		query = query.WhereGroup(func(query *model.Builder[models.Message]) *model.Builder[models.Message] {
			return query.WhereLike("subject", "%"+filters.Search+"%", false).OrWhereLike("body", "%"+filters.Search+"%", false)
		})
	}
	messages, err := query.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	count, err := model.Query[models.Message]().WhereEq("recipient_id", user.ID).WhereNull("recipient_deleted_at").WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	page := messages.Appends(url.Values{"folder": {filters.Folder}, "status": {filters.Status}, "search": {filters.Search}}).
		Map(func(message models.Message) models.MessageView { return message.ForReading() })
	props := inertia.Props{"messages": page, "unread_count": count, "filters": filters}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.messages")})
	return inertia.Render("Account/Messages", props)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(input.Body) == "" {
		return web.Invalid("body", lang.Text("messages.body_required"))
	}
	sent, err := actions.SendMessage(r, input.RecipientID, input.ClientID, input.Subject, input.Body)
	if err != nil {
		return web.Fail(err)
	}
	if !r.ExpectsJSON() {
		return web.Redirect("/account/messages?folder=sent").With("status", lang.Text("messages.sent"))
	}
	if sent.Created {
		return web.Created(sent.Message.ForReading())
	}
	return web.JSON(sent.Message.ForReading())
}

func Show(r *web.Request) *web.Response {
	message, err := models.VisibleMessages(models.CurrentUser(r).ID).With("sender", "recipient").FromRoute(r, "message")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReadMessage(&message)); err != nil {
		return web.Fail(err)
	}
	return web.JSON(message.ForReading())
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteMessage(r, id); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
