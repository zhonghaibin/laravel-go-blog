package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestVisitLogsAccessAndValidationWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/admin/visits").AssertRedirect("/admin/login")
	client.GetJSON("/admin/visits").AssertUnauthorized()
	client.ActingAs(&models.User{ID: 42, EmailVerifiedAt: new(client.Now())}).
		GetJSON("/admin/visits").AssertForbidden()
	unverified := client.ActingAs(&models.User{ID: 43, IsAdmin: true})
	unverified.GetJSON("/admin/visits").AssertForbidden()
	unverified.Get("/admin/visits").AssertRedirect("/email/verify")

	admin := client.ActingAs(&models.User{ID: 44, IsAdmin: true, EmailVerifiedAt: new(client.Now())})
	for _, test := range []struct{ field, value string }{
		{"path", strings.Repeat("x", 201)}, {"path", "/test\x00path"},
		{"ip", "invalid-ip"}, {"visitor", "admin"}, {"status", "600"},
		{"from", "2026-02-30"}, {"to", "yesterday"},
	} {
		t.Run(test.field+"="+test.value, func(t *testing.T) {
			admin.GetJSON("/admin/visits?" + url.Values{test.field: {test.value}}.Encode()).
				AssertUnprocessable().AssertInvalid(test.field)
		})
	}
	admin.GetJSON("/admin/visits?from=2026-12-18&to=2026-12-17").AssertUnprocessable().AssertInvalid("to")
}

func TestVisitLogsRecordContentPagesAndSanitizeMetadata(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	path := fmt.Sprintf("/posts/%d", post.ID)
	client.WithIP("::ffff:192.0.2.9").
		WithHeader("X-Forwarded-For", "203.0.113.99").
		WithHeader("Referer", "https://example.com/reset-password/private?email=secret@example.com#token").
		WithHeader("User-Agent", strings.Repeat("中", 600)).
		Get("/?token=private&email=secret@example.com").AssertOK()
	client.AssertDatabaseHas("visit_logs", db.Values{
		"path": "/", "ip_address": "192.0.2.9", "user_id": nil,
		"referrer": "https://example.com", "user_agent": strings.Repeat("中", 512),
		"status_code": 200, "visited_at": client.Now().UTC(),
	})
	client.Get("/posts").AssertOK()
	client.ActingAs(&user).Get(path).AssertOK()
	client.Get(fmt.Sprintf("/members/%d", user.ID)).AssertOK()
	client.Get("/posts/0").AssertNotFound()
	client.AssertDatabaseCount("visit_logs", 5).
		AssertDatabaseHas("visit_logs", db.Values{"path": path, "user_id": user.ID}).
		AssertDatabaseHas("visit_logs", db.Values{"path": "/posts/0", "status_code": 404})
}

func TestVisitLogsSkipJSONPrefetchPartialAndPrivateRoutes(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	client.GetJSON("/posts").AssertOK()
	client.Head("/").AssertOK()
	for _, header := range []string{"Purpose", "Sec-Purpose", "X-Purpose"} {
		client.WithHeader(header, "prefetch").Get("/").AssertOK()
	}
	client.WithHeader("X-Inertia", "true").WithHeader("Accept", "text/html").
		WithHeader("X-Inertia-Partial-Component", "Posts/Index").
		WithHeader("X-Inertia-Partial-Data", "posts").Get("/").AssertOK()
	client.Get("/login").AssertOK()
	client.Get("/register").AssertOK()
	client.ActingAs(&admin).GetJSON("/admin/visits").AssertOK().
		AssertJSONPath("stats.views", 0).AssertJSONPath("stats.ips", 0).
		AssertJSONPath("stats.member_views", 0).AssertJSONPath("stats.errors", 0)
	client.AssertDatabaseEmpty("visit_logs")
}

func TestVisitLogsFiltersStatisticsPaginationAndUserPrivacy(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 12, 17, 4, 0, 0, 0, time.UTC))
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	member := client.Create(factories.User)
	guests := client.CreateMany(32, factories.VisitLog, func(visit *models.VisitLog) {
		visit.Path = "/posts/123"
	})
	client.Create(factories.VisitLog.For("user", member), func(visit *models.VisitLog) {
		visit.Path, visit.StatusCode = "/posts/123", 404
		visit.IPAddress = "2001:db8::9"
	})
	client.Create(factories.VisitLog, func(visit *models.VisitLog) {
		visit.Path, visit.IPAddress = "/posts/123", ""
		visit.VisitedAt = time.Date(2026, 12, 16, 16, 0, 0, 0, time.UTC)
	})
	client.Create(factories.VisitLog, func(visit *models.VisitLog) {
		visit.Path = "/outside-range"
		visit.VisitedAt = time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	})
	client.Create(factories.VisitLog, func(visit *models.VisitLog) {
		visit.Path = "/before-range"
		visit.VisitedAt = time.Date(2026, 12, 16, 15, 59, 59, 0, time.UTC)
	})
	admin := client.ActingAs(&adminUser)
	query := "/admin/visits?from=2026-12-17&to=2026-12-17"
	admin.GetJSON(query).AssertOK().AssertHeader("Cache-Control", "private, no-store").
		AssertJSONPath("stats.views", 34).AssertJSONPath("stats.ips", 2).
		AssertJSONPath("stats.member_views", 1).AssertJSONPath("stats.errors", 1).
		AssertJSONPath("visits.total", 34).AssertJSONCount("visits.data", 30).
		AssertJSONPath("visits.data.0.user.id", member.ID).
		AssertJSONMissingPath("visits.data.0.user.email").
		AssertJSONMissingPath("visits.data.0.user.password").
		AssertJSONMissingPath("visits.data.0.user.is_admin")
	admin.GetJSON(query+"&page=2").AssertOK().AssertJSONCount("visits.data", 4).
		AssertJSONPath("visits.data.0.id", guests[2].ID).
		AssertJSONPath("visits.data.3.user", nil)
	admin.GetJSON(query+"&visitor=member&status=4xx&path=posts&ip=2001:0db8:0:0:0:0:0:9").AssertOK().
		AssertJSONPath("filters.ip", "2001:db8::9").AssertJSONPath("visits.total", 1).
		AssertJSONPath("stats.views", 1).AssertJSONPath("stats.errors", 1)
	admin.GetJSON(query+"&visitor=guest&status=2xx&ip=::ffff:192.0.2.1").AssertOK().
		AssertJSONPath("filters.ip", "192.0.2.1").AssertJSONPath("visits.total", 32).
		AssertJSONPath("stats.ips", 1).AssertJSONPath("stats.member_views", 0)
	admin.GetJSON(query+"&path=missing").AssertOK().AssertJSONPath("visits.total", 0).
		AssertJSONPath("stats.views", 0).AssertJSONPath("stats.ips", 0)
	client.AssertDatabaseCount("visit_logs", 36)
}

func TestVisitLogsSurviveUserDeletion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	visit := client.Create(factories.VisitLog.For("user", user))
	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("visit_logs", db.Values{"id": visit.ID, "user_id": nil, "path": visit.Path})
}
