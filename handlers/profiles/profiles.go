package profiles

import (
	"context"
	"net/url"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
	"app/support/adminaccess"
)

type Input struct {
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
	Website   string `json:"website"`
	Version   int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(lang.Text("validation.required")),
			rule.Max(100).Message(lang.Text("validation.max.string")),
			rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex")),
		).Label(lang.Text("attributes.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Bio, rule.Max(500).Message(lang.Text("validation.max.string")), rule.NotRegex(`\x00`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.bio")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.AvatarURL, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.avatar_url")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Website, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.website")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	posts, err := model.Query[models.Post]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	comments, err := model.Query[models.Comment]().WhereEq("user_id", user.ID).WhereNull("removed_at").Count(r)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	pending, err := model.Query[models.Comment]().WhereEq("user_id", user.ID).WhereEq("status", models.CommentPending).WhereNull("removed_at").Count(r)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	connections, err := models.CountConnections(r, user.ID)
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	data := inertia.Props{"email_verification": map[string]any{"verified": user.HasVerifiedEmail(), "verification_required": models.EmailVerificationRequired(r), "mail_available": services.From(r).Mail.Available(), "resend_url": "/account/email/verification-notification"}, "user": user, "stats": map[string]any{"posts": posts, "comments": comments, "pending_comments": pending, "following": connections.Following, "followers": connections.Followers}}
	if r.ExpectsJSON() {
		return web.JSON(data)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.account")})
	return inertia.Render("Account/Index", data)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if strings.TrimSpace(form.Name) == "" {
		return web.Invalid("name", lang.Text("account.name_required"))
	}
	if !ValidURL(form.AvatarURL) {
		return web.Invalid("avatar_url", lang.Text("account.avatar_invalid"))
	}
	if !ValidURL(form.Website) {
		return web.Invalid("website", lang.Text("account.website_invalid"))
	}
	user, err := db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (models.User, error) {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return models.User{}, err
		}
		ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, models.CurrentUser(r).ID)
		if err != nil {
			return models.User{}, err
		}
		if !models.EmailAllowed(ctx, &user) {
			return models.User{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
		}
		if user.ProfileVersion != form.Version {
			return models.User{}, web.Errorf(409, "%s", lang.Text("account.stale"))
		}
		if err := model.Update(ctx, &user, db.Values{
			"name": strings.TrimSpace(form.Name), "bio": strings.TrimSpace(form.Bio),
			"avatar_url": strings.TrimSpace(form.AvatarURL), "website": strings.TrimSpace(form.Website),
			"profile_version": user.ProfileVersion + 1,
		}); err != nil {
			return models.User{}, err
		}
		return user, nil
	})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"user": user})
	}
	return web.Redirect("/account").With("status", lang.Text("account.saved"))
}

func ValidURL(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	if strings.ContainsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return false
	}
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != "" && parsed.User == nil
}
