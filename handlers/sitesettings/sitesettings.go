package sitesettings

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/services"
	"app/support/adminaccess"
)

type Input struct {
	ShowActiveUsers          *bool  `json:"show_active_users"`
	ShowPopularPosts         *bool  `json:"show_popular_posts"`
	ShowLatestComments       *bool  `json:"show_latest_comments"`
	RequireEmailVerification *bool  `json:"require_email_verification"`
	CurrentPassword          string `json:"current_password"`
	CommentsEnabled          *bool  `json:"comments_enabled"`
	CommentsRequireApproval  *bool  `json:"comments_require_approval"`
	Name                     string `json:"name"`
	Description              string `json:"description"`
	Image                    string `json:"image"`
	Indexable                *bool  `json:"indexable"`
	FooterText               string `json:"footer_text"`
	RegistrationOpen         *bool  `json:"registration_open"`
	Version                  int64  `json:"version"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShowActiveUsers).Label(lang.Text("attributes.show_active_users")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ShowPopularPosts).Label(lang.Text("attributes.show_popular_posts")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.ShowLatestComments).Label(lang.Text("attributes.show_latest_comments")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.RequireEmailVerification).Label(lang.Text("mailsettings.require_verification")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CurrentPassword, rule.When(f.RequireEmailVerification != nil, rule.Required.Message(lang.Text("validation.required"))), rule.Max(1024).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.current_password")),
		rule.Field(&f.CommentsEnabled).Label(lang.Text("attributes.comments_enabled")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.CommentsRequireApproval).Label(lang.Text("attributes.comments_require_approval")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Name, rule.Required.Message(lang.Text("validation.required")), rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.name")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Description, rule.Required.Message(lang.Text("validation.required")), rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.description")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Image, rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.image")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.FooterText, rule.Max(300).Message(lang.Text("validation.max.string"))).Label(lang.Text("attributes.footer_text")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Indexable, rule.Required.Message(lang.Text("validation.required"))).Label(lang.Text("attributes.indexable")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.RegistrationOpen, rule.Required.Message(lang.Text("validation.required"))).Label(lang.Text("attributes.registration_open")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")).Invalid(lang.Text("validation.invalid")),
	)
}

func Edit(r *web.Request) *web.Response {
	settings, err := services.From(r).LoadSiteSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	site := services.From(services.WithSite(r, settings)).SEO
	settings.Name, settings.Description, settings.Image, settings.Indexable = site.Name, site.Description, site.Image, site.Indexable
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"settings": settings, "site_url": site.BaseURL})
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.settings")})
	return inertia.Render("Admin/Settings", inertia.Props{"settings": settings, "siteURL": site.BaseURL})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	site := services.From(r).SEO
	site.Name, site.Description, site.Image = strings.TrimSpace(form.Name), strings.TrimSpace(form.Description), strings.TrimSpace(form.Image)
	site.Indexable = *form.Indexable
	if err := site.Validate(); err != nil {
		return web.Invalid("image", lang.Text("settings.image_invalid"))
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		if form.RequireEmailVerification != nil {
			if _, err := actions.LockAdminAuthorityFor(ctx, form.CurrentPassword, "settings.manage"); err != nil {
				return err
			}
		}
		settings, err := model.Query[models.SiteSetting]().LockForUpdate().Find(ctx, 1)
		if err != nil {
			return err
		}
		if form.RequireEmailVerification == nil {
			if err := lockSettingsAuthority(ctx, settings); err != nil {
				return err
			}
		}
		if settings.Version != form.Version {
			return web.Errorf(http.StatusConflict, "%s", lang.Text("settings.stale"))
		}
		settings.Name, settings.Description, settings.Image, settings.Indexable = site.Name, site.Description, site.Image, site.Indexable
		settings.FooterText, settings.RegistrationOpen = strings.TrimSpace(form.FooterText), *form.RegistrationOpen
		if form.CommentsEnabled != nil {
			settings.CommentsEnabled = *form.CommentsEnabled
		}
		if form.CommentsRequireApproval != nil {
			settings.CommentsRequireApproval = *form.CommentsRequireApproval
		}
		if form.RequireEmailVerification != nil {
			if *form.RequireEmailVerification {
				mailSettings, err := model.Query[models.MailSetting]().SharedLock().Find(ctx, 1)
				if err != nil {
					return err
				}
				if !mailSettings.Available() {
					return &web.InputError{Fields: validation.Errors{{Field: "require_email_verification", Messages: []string{lang.Text("mailsettings.policy_requires_mail")}}}}
				}
				actor, err := model.Query[models.User]().SharedLock().Find(ctx, models.CurrentUser(ctx).ID)
				if err != nil {
					return err
				}
				if !actor.HasVerifiedEmail() {
					return &web.InputError{Fields: validation.Errors{{Field: "require_email_verification", Messages: []string{lang.Text("mailsettings.policy_requires_self")}}}}
				}
			}
			settings.RequireEmailVerification = *form.RequireEmailVerification
		}
		if form.ShowActiveUsers != nil {
			settings.ShowActiveUsers = *form.ShowActiveUsers
		}
		if form.ShowPopularPosts != nil {
			settings.ShowPopularPosts = *form.ShowPopularPosts
		}
		if form.ShowLatestComments != nil {
			settings.ShowLatestComments = *form.ShowLatestComments
		}
		settings.Configured = true
		settings.Version++
		return model.Save(ctx, &settings)
	})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	return web.Redirect("/admin/settings").With("status", lang.Text("settings.saved"))
}

func lockSettingsAuthority(ctx context.Context, settings models.SiteSetting) error {
	current := models.CurrentUser(ctx)
	if current == nil {
		return auth.ErrUnauthenticated
	}
	actor, err := model.Query[models.User]().SharedLock().Find(ctx, current.ID)
	if err != nil {
		return err
	}
	access, err := models.LoadAdminAccess(db.Writer(ctx), &actor)
	if err != nil {
		return err
	}
	if (settings.RequireEmailVerification && !actor.HasVerifiedEmail()) || !models.HasAdminPermission(models.WithAdminAccess(ctx, access), &actor, "settings.manage") {
		return web.Errorf(http.StatusForbidden, "%s", lang.Text("admin.permissions_changed"))
	}
	return nil
}
