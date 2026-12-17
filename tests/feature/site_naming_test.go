package feature_test

import (
	"app/bootstrap"
	"testing"
	"time"
)

func TestLegacyLinksPreserveRequestsWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t).WithoutRedirects()
	for _, path := range []string{"/blog/posts/42?from=nav&category=%E6%8A%80%E6%9C%AF", "/blog/login", "/blog/account", "/blog?search=hello"} {
		expected := path[len("/blog"):]
		if expected == "" || expected[0] == '?' {
			expected = "/" + expected
		}
		client.Get(path).AssertStatus(308).AssertHeader("Location", expected).
			AssertHeader("Cache-Control", "private, no-store")
	}
	client.PostJSON("/blog/posts/42/like?from=old", nil).AssertStatus(308).
		AssertHeader("Location", "/posts/42/like?from=old")
	client.PutJSON("/blog/account/profile", map[string]any{"name": "测试"}).AssertStatus(308).
		AssertHeader("Location", "/account/profile")
	client.DeleteJSON("/blog/posts/42", nil).AssertStatus(308).
		AssertHeader("Location", "/posts/42")
	client.Get("/blogger").AssertNotFound()
}

func TestVerificationLinksKeepSignatureValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/blog/email/verify/1/invalid?signature=invalid").AssertForbidden()
	client.Get("/email/verify/1/invalid?signature=invalid").AssertForbidden()
	client.Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail")
	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
	oldLink := client.TemporarySignedRoute("legacy.verification.verify", time.Minute, "id", 1, "hash", "hash")
	newLink := client.TemporarySignedRoute("verification.verify", time.Minute, "id", 1, "hash", "hash")
	client.Travel(2 * time.Minute)
	client.Get(oldLink).AssertForbidden()
	client.Get(newLink).AssertForbidden()
}

func TestPendingMailKeepsTransportWithoutDatabase(t *testing.T) {
	options := bootstrap.Options()
	if options.Mailers["site"] == nil || options.Mailers["blog"] == nil {
		t.Fatal("new and pending queued mail must have a transport")
	}
}
