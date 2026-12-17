package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/events"
	"app/listeners"
	"app/models"
	"app/services"
	"app/tests"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
)

func configureTestMail(t *testing.T, client *laraveltest.Client, required bool) {
	t.Helper()
	settings, err := model.Find[models.SiteSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"require_email_verification": required}); err != nil {
		t.Fatal(err)
	}
	settingsMail, err := model.Find[models.MailSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settingsMail, db.Values{"enabled": true, "host": "smtp.example.com", "port": 587, "encryption": "starttls", "from_address": "sender@example.com"}); err != nil {
		t.Fatal(err)
	}
}

func TestEmailSettingsAuthorizationAndOptionalVerificationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.GetJSON("/admin/settings/mail").AssertUnauthorized()
	client.PutJSON("/admin/settings/mail", map[string]any{}).AssertUnauthorized()
	client.GetJSON("/account/email/verification").AssertUnauthorized()
	client.PostJSON("/account/email/verification-notification", nil).AssertUnauthorized()
	services.From(client.Context()).LoadAdminAccess = func(ctx context.Context, user *models.User) (models.AdminAccess, error) {
		return models.AdminAccess{UserID: user.ID, Permissions: []string{"settings.view"}}, nil
	}
	reader := client.ActingAs(&models.User{ID: 3})
	reader.GetJSON("/admin/settings/mail").AssertForbidden()
	reader.PutJSON("/admin/settings/mail", map[string]any{}).AssertForbidden()
	required := false
	services.From(client.Context()).LoadSiteSettings = func(context.Context) (models.SiteSetting, error) {
		return models.SiteSetting{RequireEmailVerification: required, RegistrationOpen: true, Version: 1}, nil
	}
	pending := client.ActingAs(&models.User{ID: 4, IsAdmin: true, Email: "pending@example.com"})
	pending.Get("/admin/login").AssertRedirect("/admin")
	pending.GetJSON("/account/email/verification").AssertOK().AssertJSONPath("verified", false).AssertJSONPath("verification_required", false)
	pending.GetJSON("/admin/settings/mail").AssertOK().AssertJSONMissingPath("settings.password").AssertJSONPath("has_password", false)
	pending.PutJSON("/admin/settings/mail", map[string]any{}).AssertUnprocessable().AssertInvalid("enabled", "current_password")
	pending.PutJSON("/admin/settings", map[string]any{"name": "博客", "description": "说明", "indexable": true, "registration_open": true, "version": 1, "require_email_verification": true}).AssertUnprocessable().AssertInvalid("current_password")
	required = true
	pending.GetJSON("/admin/settings/mail").AssertForbidden()
	pending.GetJSON("/account/email/verification").AssertOK().AssertJSONPath("verification_required", true)
	pending.PostJSON("/posts/1/comments", map[string]any{"body": "hello"}).AssertForbidden()
}

func TestMissingMailReturnsClearStatusWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	emails := mailtest.New(client)
	client.PostJSON("/email/verification-notification", map[string]any{"email": "missing@example.com"}).AssertStatus(503)
	client.PostJSON("/forgot-password", map[string]any{"email": "missing@example.com"}).AssertStatus(503)
	if err := listeners.SendRegistrationVerification(client.Context(), events.UserRegistered{UserID: 23, Email: "missing@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := listeners.SendChangedEmailVerification(client.Context(), events.UserEmailChanged{UserID: 23, Email: "missing@example.com"}); err != nil {
		t.Fatal(err)
	}
	emails.AssertNothingSent()
}

func TestUnverifiedRegistrationWithoutMailCanLoginAndUseCommunity(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.PostJSON("/register", map[string]any{"name": "读者", "email": "new@example.com", "password": "password", "password_confirmation": "password"}).AssertCreated().JSON[models.User]()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "password"}).AssertOK().AssertAuthenticatedAs(&user)
	reader := client.ActingAs(&user)
	reader.GetJSON("/account").AssertOK().AssertJSONPath("email_verification.verified", false)
	reader.PostJSON("/account/email/verification-notification", nil).AssertStatus(503)
	recipient := client.Create(factories.User.State(factories.Unverified))
	post := client.Create(factories.Post.For("user", recipient))
	reader.PostJSON(fmt.Sprintf("/posts/%d/comments", post.ID), map[string]any{"body": "未验证邮箱也可评论"}).AssertCreated()
	reader.PostJSON(fmt.Sprintf("/posts/%d/like", post.ID), nil).AssertOK()
	reader.PostJSON("/account/messages", map[string]any{"recipient_id": recipient.ID, "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491", "body": "你好"}).AssertCreated()
	reader.PutJSON("/account/profile", map[string]any{"name": "更新", "version": user.ProfileVersion}).AssertOK()
	reader.PutJSON("/account/email", map[string]any{"email": "changed@example.com", "version": user.ProfileVersion + 1, "current_password": "password"}).AssertOK().AssertJSONPath("verification_required", false).AssertGuest()
	client.PostJSON("/login", map[string]any{"email": "changed@example.com", "password": "password"}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
	emails.AssertNothingSent()
}

func TestOptionalVerificationCanBeCompletedFromAccount(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, false)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))
	reader := client.ActingAs(&user)
	reader.PostJSON("/account/email/verification-notification", map[string]any{"email": other.Email}).AssertOK()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 || !sent[0].Email.HasTo(user.Email) || sent[0].Email.HasTo(other.Email) {
		t.Fatal("verification must use the current account email")
	}
	reader.PostJSON("/account/email/verification-notification", nil).AssertTooManyRequests()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	reader.Get(link.RequestURI()).AssertRedirect("/account")
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email_verified_at": nil})
	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "password"}).AssertOK()
	client.GetJSON("/account/email/verification").AssertOK().AssertJSONPath("verified", true)
	client.PostJSON("/account/email/verification-notification", nil).AssertOK()
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
}

func TestMailSettingsEncryptCredentialsPreserveAndClearPassword(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	reader := client.ActingAs(&admin)
	input := map[string]any{"enabled": true, "host": "smtp.example.com", "port": 587, "encryption": "starttls", "username": "sender", "password": "secret-authorization-code", "from_address": "sender@example.com", "from_name": "博客", "version": 1, "current_password": "wrong"}
	reader.PutJSON("/admin/settings/mail", input).AssertUnprocessable().AssertInvalid("current_password")
	input["current_password"] = "password"
	reader.PutJSON("/admin/settings/mail", input).AssertOK()
	stored, err := model.Find[models.MailSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Password == "" || stored.Password == input["password"] {
		t.Fatal("SMTP password was not encrypted")
	}
	plain, err := crypt.DecryptString(client.Context(), stored.Password)
	if err != nil || plain != input["password"] {
		t.Fatal("SMTP password cannot be decrypted")
	}
	reader.GetJSON("/admin/settings/mail").AssertOK().AssertJSONPath("has_password", true).AssertJSONMissingPath("settings.password").AssertDontSee(stored.Password).AssertDontSee(plain)
	reader.PutJSON("/admin/settings/mail", input).AssertConflict()
	input["version"], input["password"] = stored.Version, ""
	reader.PutJSON("/admin/settings/mail", input).AssertOK()
	preserved, err := model.Find[models.MailSetting](client.Context(), 1)
	if err != nil || preserved.Password != stored.Password {
		t.Fatal("blank password must preserve existing credentials")
	}
	input["version"], input["clear_password"] = preserved.Version, true
	reader.PutJSON("/admin/settings/mail", input).AssertUnprocessable().AssertInvalid("host")
	input["enabled"] = false
	reader.PutJSON("/admin/settings/mail", input).AssertOK()
	reader.GetJSON("/admin/settings/mail").AssertOK().AssertJSONPath("has_password", false)
}

func TestVerificationPolicyRequiresMailAndPreventsDisablingIt(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	reader := client.ActingAs(&admin)
	settings, err := model.Find[models.SiteSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	input := map[string]any{"name": "博客", "description": "测试博客", "indexable": true, "registration_open": true, "version": settings.Version, "require_email_verification": true, "current_password": "password"}
	reader.PutJSON("/admin/settings", input).AssertUnprocessable().AssertInvalid("require_email_verification")
	configureTestMail(t, client, false)
	reader.PutJSON("/admin/settings", input).AssertRedirect("/admin/settings")
	reader.PutJSON("/admin/settings/mail", map[string]any{"enabled": false, "host": "", "port": 587, "encryption": "starttls", "from_address": "", "version": 1, "current_password": "password"}).AssertUnprocessable().AssertInvalid("enabled")
	input["version"], input["require_email_verification"] = settings.Version+1, false
	reader.PutJSON("/admin/settings", input).AssertRedirect("/admin/settings")
	reader.PutJSON("/admin/settings/mail", map[string]any{"enabled": false, "host": "", "port": 587, "encryption": "starttls", "from_address": "", "version": 1, "current_password": "password"}).AssertOK()
}

func TestVerificationListenerSkipsVerifiedAndChangedAddresses(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, false)
	emails := mailtest.New(client)
	verified := client.Create(factories.User)
	pending := client.Create(factories.User.State(factories.Unverified))
	if err := listeners.SendRegistrationVerification(client.Context(), events.UserRegistered{UserID: verified.ID, Email: verified.Email, VerificationURL: "unused"}); err != nil {
		t.Fatal(err)
	}
	if err := listeners.SendChangedEmailVerification(client.Context(), events.UserEmailChanged{UserID: pending.ID, Email: "old@example.com", VerificationURL: "unused"}); err != nil {
		t.Fatal(err)
	}
	emails.AssertNothingSent()
}

func TestRegistrationWithMailSendsVerificationWhileLoginIsOptional(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, false)
	emails := mailtest.New(client)
	user := client.PostJSON("/register", map[string]any{"name": "读者", "email": "optional@example.com", "password": "password", "password_confirmation": "password"}).AssertCreated().JSON[models.User]()
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "password"}).AssertOK()
	if err := model.Update(client.Context(), &user, db.Values{"is_admin": true}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/admin/login", map[string]any{"email": user.Email, "password": "password"}).AssertRedirect("/admin")
	client.GetJSON("/admin/settings/mail").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}
