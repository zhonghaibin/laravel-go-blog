package feature_test

import (
	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSiteUsersCanRegisterLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)

	client.GetJSON("/session").AssertOK().AssertJSONPath("user", nil)
	user := client.PostJSON("/register", map[string]any{
		"name": "博主", "email": "Author@Example.com",
		"password": "secret123", "password_confirmation": "secret123",
	}).AssertCreated().AssertJSONPath("email", "author@example.com").
		AssertJSONMissingPath("password").
		AssertJSONMissingPath("remember_token").JSON[models.User]()

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "secret123"}).AssertUnprocessable().AssertGuest()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.GetJSON(link.RequestURI()).AssertOK().AssertJSONPath("verified", true).AssertGuest()
	stored, err = model.Find[models.User](client.Context(), user.ID)
	if err != nil || !stored.HasVerifiedEmail() {
		t.Fatalf("email verification was not persisted: %v", err)
	}
	if !hash.Check("secret123", stored.Password) {
		t.Fatal("password was not hashed correctly")
	}

	client.PostJSON("/login", map[string]any{
		"email": "AUTHOR@example.com", "password": "secret123",
	}).AssertOK().AssertAuthenticatedAs(&stored).
		AssertJSONPath("user.id", stored.ID).AssertJSONMissingPath("user.password")
	client.GetJSON("/session").AssertOK().AssertJSONPath("user.id", stored.ID)
	client.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文"}).AssertCreated()
	client.PostJSON("/logout", nil).AssertNoContent().AssertGuest()
	client.GetJSON("/session").AssertOK().AssertJSONPath("user", nil)
	client.PostJSON("/posts", map[string]any{"title": "标题", "body": "正文"}).AssertUnauthorized()
}

func TestSiteRegistrationRejectsInvalidAndDuplicateAccounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.Email = "existing@example.com"
	})

	client.PostJSON("/register", map[string]any{
		"name": "重复用户", "email": strings.ToUpper(user.Email),
		"password": "secret123", "password_confirmation": "secret123",
	}).AssertStatus(422).AssertInvalid("email")
	client.PostJSON("/register", map[string]any{
		"name": "", "email": "invalid",
		"password": "short", "password_confirmation": "different",
	}).AssertStatus(422).AssertInvalid("name", "email", "password")
	client.PostJSON("/register", map[string]any{
		"name": "博主", "email": "new@example.com",
		"password": strings.Repeat("密", 25), "password_confirmation": strings.Repeat("密", 25),
	}).AssertStatus(422).AssertInvalid("password")
	client.AssertDatabaseCount("users", 1)
}

func TestSiteLoginRejectsInvalidCredentialsAndLimitsAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.PostJSON("/login", map[string]any{
			"email": user.Email, "password": "wrong-password",
		}).AssertStatus(422).AssertInvalid("email").AssertGuest()
	}
	client.PostJSON("/login", map[string]any{
		"email": user.Email, "password": "wrong-password",
	}).AssertTooManyRequests().AssertGuest()
}
