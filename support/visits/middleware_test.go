package visits

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/models"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestReferrerOriginRemovesPrivateURLParts(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"https://example.com/reset-password/secret?email=private@example.com#token", "https://example.com"},
		{"http://example.com:8080/path", "http://example.com:8080"},
		{"https://[2001:db8::1]:8443/path", "https://[2001:db8::1]:8443"},
		{"https://user:password@example.com/path", ""},
		{"javascript:alert(1)", ""}, {"//example.com/path", ""}, {"/relative/path", ""},
		{"https://example.com/\r\nCookie: secret", ""}, {"https://", ""}, {"", ""},
	} {
		t.Run(test.input, func(t *testing.T) {
			if got := referrerOrigin(test.input); got != test.want {
				t.Fatalf("origin = %q; want %q", got, test.want)
			}
		})
	}
}

func TestCleanTextLimitsUnicodeAndRemovesControlCharacters(t *testing.T) {
	if got := cleanText("浏\x00览\r\n器\t😀�", 20); got != "浏览器😀" {
		t.Fatalf("unsafe text: %q", got)
	}
	if got := cleanText(strings.Repeat("中😀", 600), 512); got != strings.Repeat("中😀", 256) {
		t.Fatal("Unicode text was not truncated to 512 characters")
	}
}

func TestTrackableExcludesBackgroundAndNonPageRequests(t *testing.T) {
	for _, test := range []struct {
		name, method string
		headers      http.Header
		want         bool
	}{
		{"page", "GET", nil, true},
		{"inertia navigation", "GET", http.Header{"X-Inertia": {"true"}, "X-Requested-With": {"XMLHttpRequest"}, "Accept": {"text/html, application/xhtml+xml"}}, true},
		{"head", "HEAD", nil, false},
		{"write", "POST", nil, false},
		{"json", "GET", http.Header{"Accept": {"application/json"}}, false},
		{"ajax", "GET", http.Header{"X-Requested-With": {"XMLHttpRequest"}}, false},
		{"partial", "GET", http.Header{"X-Inertia-Partial-Data": {"posts"}}, false},
		{"partial except", "GET", http.Header{"X-Inertia-Partial-Except": {"posts"}}, false},
		{"prefetch", "GET", http.Header{"Purpose": {"prefetch"}}, false},
		{"prerender", "GET", http.Header{"Sec-Purpose": {"prefetch;prerender"}}, false},
		{"legacy prefetch", "GET", http.Header{"X-Purpose": {"PREFETCH"}}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/posts", nil)
			for name, values := range test.headers {
				for _, value := range values {
					request.Header.Add(name, value)
				}
			}
			if got := trackable(web.NewRequest(request)); got != test.want {
				t.Fatalf("trackable = %v; want %v", got, test.want)
			}
		})
	}
}

func TestVisitRecordingFailureKeepsPageResponseWithoutDatabase(t *testing.T) {
	var reported []error
	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/test", func(*web.Request) *web.Response {
				return web.Text("page stays available")
			}).Middleware(Record{})
		}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[models.User]{}) },
		Errors: web.Errors{Report: func(_ context.Context, err error) {
			reported = append(reported, err)
		}},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory",
		"OTEL_SDK_DISABLED": "true", "QUEUE_CONNECTION": "sync", "WORKFLOW_STORE": "memory",
	}))
	client.Get("/test").AssertOK().AssertSee("page stays available")
	if len(reported) != 1 || !strings.Contains(reported[0].Error(), "record site page visit:") {
		t.Fatalf("visit write failure not reported: %v", reported)
	}
	client.WithHeader("Purpose", "prefetch").Get("/test").AssertOK()
	client.GetJSON("/test").AssertOK()
	if len(reported) != 1 {
		t.Fatalf("excluded requests tried to write visits: %v", reported)
	}
}
