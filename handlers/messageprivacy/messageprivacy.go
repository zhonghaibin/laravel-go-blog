package messageprivacy

import (
	"app/actions"
	"app/lang"
	"app/models"
	"app/support/adminaccess"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	MessagePrivacy string `json:"message_privacy"`
	Version        int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MessagePrivacy, rule.Required.Message(lang.Text("validation.required")), rule.In(models.MessagesEveryone, models.MessagesClosed, models.MessagesFollowing, models.MessagesMutual).Message(lang.Text("validation.in"))).Label(lang.Text("attributes.message_privacy")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	privacy := user.MessagePrivacy
	if privacy == "" {
		privacy = models.MessagesEveryone
	}
	props := inertia.Props{"privacy": map[string]any{"message_privacy": privacy, "version": max(1, user.PrivacyVersion)}}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.message_privacy")})
	return inertia.Render("Account/Privacy", props)
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := actions.UpdateMessagePrivacy(r, input.MessagePrivacy, input.Version)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"privacy": map[string]any{"message_privacy": user.MessagePrivacy, "version": user.PrivacyVersion}})
	}
	return web.Redirect("/account/privacy").With("status", lang.Text("social.privacy_saved"))
}
