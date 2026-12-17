package mailsettings

import (
	"context"
	"net"
	netmail "net/mail"
	"strings"
	"unicode"

	"app/actions"
	"app/lang"
	"app/models"
	"app/services"
	"app/support/adminaccess"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Enabled         *bool  `json:"enabled"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	Encryption      string `json:"encryption"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	ClearPassword   bool   `json:"clear_password"`
	FromAddress     string `json:"from_address"`
	FromName        string `json:"from_name"`
	Version         int64  `json:"version"`
	CurrentPassword string `json:"current_password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required.Message(lang.Text("validation.required"))).Invalid(lang.Text("validation.invalid")).Label(lang.Text("mailsettings.enabled")),
		rule.Field(&f.Host, rule.Max(253).Message(lang.Text("validation.max.string"))).Label(lang.Text("mailsettings.host")),
		rule.Field(&f.Port, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric")), rule.Max(65535).Message(lang.Text("validation.max.numeric"))).Label(lang.Text("mailsettings.port")),
		rule.Field(&f.Encryption, rule.Required.Message(lang.Text("validation.required")), rule.In("starttls", "tls", "none").Message(lang.Text("mailsettings.encryption_invalid"))).Label(lang.Text("mailsettings.encryption")),
		rule.Field(&f.Username, rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("mailsettings.username")),
		rule.Field(&f.Password, rule.Max(2048).Message(lang.Text("validation.max.string"))).Label(lang.Text("mailsettings.password")),
		rule.Field(&f.ClearPassword).Invalid(lang.Text("validation.invalid")).Label(lang.Text("mailsettings.clear_password")),
		rule.Field(&f.FromAddress, rule.Max(255).Message(lang.Text("validation.max.string"))).Label(lang.Text("mailsettings.from_address")),
		rule.Field(&f.FromName, rule.Max(100).Message(lang.Text("validation.max.string"))).Label(lang.Text("mailsettings.from_name")),
		rule.Field(&f.Version, rule.Required.Message(lang.Text("validation.required")), rule.Min(1).Message(lang.Text("validation.min.numeric"))).Label(lang.Text("attributes.version")),
		rule.Field(&f.CurrentPassword, rule.Required.Message(lang.Text("validation.required")), auth.CurrentPassword.Message(lang.Text("validation.current_password"))).Label(lang.Text("attributes.current_password")),
	)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("settings.manage")); err != nil {
		return web.Fail(err)
	}
	settings, err := services.From(r).LoadMailSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"settings": settings, "has_password": settings.Password != "", "available": settings.Available()}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.mail_settings")})
	return inertia.Render("Admin/MailSettings", props)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired("settings.manage")); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	form.Host, form.Username = strings.TrimSpace(form.Host), strings.TrimSpace(form.Username)
	form.FromAddress, form.FromName = strings.TrimSpace(form.FromAddress), strings.TrimSpace(form.FromName)
	if form.Host != "" && !ValidHost(form.Host) {
		return web.Invalid("host", lang.Text("mailsettings.host_invalid"))
	}
	if form.FromAddress != "" {
		address, err := netmail.ParseAddress(form.FromAddress)
		if err != nil || address.Address != form.FromAddress {
			return web.Invalid("from_address", lang.Text("mailsettings.address_invalid"))
		}
	}
	if strings.ContainsAny(form.FromName+form.Username, "\r\n\x00") {
		return web.Invalid("from_name", lang.Text("mailsettings.invalid_value"))
	}
	if form.Password != "" && form.ClearPassword {
		return web.Invalid("password", lang.Text("mailsettings.password_conflict"))
	}
	if form.Username != "" && form.Encryption == "none" {
		return web.Invalid("encryption", lang.Text("mailsettings.auth_requires_tls"))
	}
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		if _, err := actions.LockAdminAuthorityFor(ctx, form.CurrentPassword, "settings.manage"); err != nil {
			return err
		}
		settings, err := model.Query[models.MailSetting]().LockForUpdate().Find(ctx, 1)
		if err != nil {
			return err
		}
		if settings.Version != form.Version {
			return web.Errorf(409, "%s", lang.Text("settings.stale"))
		}
		settings.Enabled, settings.Host, settings.Port = *form.Enabled, form.Host, form.Port
		settings.Encryption, settings.Username = form.Encryption, form.Username
		settings.FromAddress, settings.FromName = form.FromAddress, form.FromName
		if form.ClearPassword {
			settings.Password = ""
		}
		if form.Password != "" {
			settings.Password, err = crypt.EncryptString(ctx, form.Password)
			if err != nil {
				return err
			}
		}
		if settings.Enabled && !settings.Available() {
			return &web.InputError{Fields: validation.Errors{{Field: "host", Messages: []string{lang.Text("mailsettings.incomplete")}}}}
		}
		site, err := model.Find[models.SiteSetting](ctx, 1)
		if err != nil {
			return err
		}
		if site.RequireEmailVerification && !settings.Available() {
			return &web.InputError{Fields: validation.Errors{{Field: "enabled", Messages: []string{lang.Text("mailsettings.required_for_login")}}}}
		}
		settings.Version++
		return model.Save(ctx, &settings)
	})
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": lang.Text("mailsettings.saved")})
	}
	return web.Redirect("/admin/settings/mail").With("status", lang.Text("mailsettings.saved"))
}

func ValidHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if len(host) == 0 || len(host) > 253 || strings.ContainsFunc(host, unicode.IsSpace) {
		return false
	}
	host = strings.TrimSuffix(host, ".")
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, char := range label {
			if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-') {
				return false
			}
		}
	}
	return true
}
