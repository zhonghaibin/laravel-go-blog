package legacy

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/web"
)

const VerificationPath = "/blog/email/verify/{id}/{hash}"
const Mailer = "blog"

func Path(path string) string {
	if path == "/blog" {
		return "/"
	}
	if strings.HasPrefix(path, "/blog/") {
		return "/" + strings.TrimLeft(strings.TrimPrefix(path, "/blog/"), "/")
	}
	return path
}

func NavigationURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return raw
	}
	canonical := Path(parsed.Path)
	if canonical == parsed.Path {
		return raw
	}
	parsed.Path, parsed.RawPath = canonical, ""
	return parsed.String()
}

type Paths struct{}

func (Paths) Handle(r *web.Request, next web.Next) *web.Response {
	// Already-issued verification links must be checked against their original signed path.
	if strings.HasPrefix(r.URL.Path, "/blog/email/verify/") {
		return next(r)
	}
	canonical := Path(r.URL.Path)
	if canonical == r.URL.Path {
		return next(r)
	}
	location := *r.URL
	location.Scheme, location.Host, location.User, location.Opaque = "", "", nil, ""
	location.Path, location.RawPath = canonical, ""
	return web.Redirect(location.RequestURI()).WithStatus(http.StatusPermanentRedirect).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Robots-Tag", "noindex, nofollow")
}
