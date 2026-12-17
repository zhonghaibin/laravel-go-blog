package feature_test

import (
	"context"
	"testing"

	"app/models"
	"app/services"
)

func TestFrontendManagementEntryPointsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/admin/pages/create").AssertRedirect("/admin/login")
	reader := client.ActingAs(&models.User{ID: 3, EmailVerifiedAt: new(client.Now())})
	reader.Get("/admin/pages/create").AssertForbidden()
	admin := client.ActingAs(&models.User{ID: 4, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	admin.Get("/admin/pages/create").AssertOK().AssertInertia("Admin/PageEditor").
		AssertProp("page", nil).AssertTitle("页面管理 · 日常随笔")
	services.From(client.Context()).LoadMailSettings = func(context.Context) (models.MailSetting, error) {
		return models.MailSetting{Enabled: true, Host: "smtp.example.test", Port: 587,
			Encryption: "starttls", FromAddress: "sender@example.test", Password: "private-password", Version: 2}, nil
	}
	admin.Get("/admin/settings/mail").AssertOK().AssertInertia("Admin/MailSettings").
		AssertProp("has_password", true).AssertProp("available", true).AssertTitle("邮件配置 · 日常随笔")
	admin.GetJSON("/admin/settings/mail").AssertOK().
		AssertJSONMissingPath("settings.password").AssertJSONPath("has_password", true)
}
