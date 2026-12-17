package visits

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"unicode"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Record struct{}

func (Record) Handle(r *web.Request, next web.Next) *web.Response {
	if !trackable(r) {
		return next(r)
	}
	started := date.Now(r)
	response := next(r)
	status := response.Status
	if status == 0 {
		status = http.StatusOK
	}
	visit := models.VisitLog{
		Path: cleanText(r.URL.Path, 2048), Referrer: referrerOrigin(r.Referer()),
		UserAgent: cleanText(r.UserAgent(), 512), StatusCode: status,
		DurationMS: max(0, date.Now(r).Sub(started).Milliseconds()), VisitedAt: started.UTC(),
	}
	if address, err := netip.ParseAddr(r.IP()); err == nil {
		visit.IPAddress = address.Unmap().String()
	}
	if user := models.CurrentUser(r); user != nil {
		visit.UserID = new(user.ID)
	}
	r.Background(func(ctx context.Context) error {
		if err := model.Create(ctx, &visit); err != nil {
			return fmt.Errorf("record site page visit: %w", err)
		}
		return nil
	})
	return response
}

func trackable(r *web.Request) bool {
	if r.Method != http.MethodGet || r.ExpectsJSON() {
		return false
	}
	if r.Header.Get("X-Inertia-Partial-Data") != "" || r.Header.Get("X-Inertia-Partial-Except") != "" {
		return false
	}
	for _, name := range []string{"Purpose", "Sec-Purpose", "X-Purpose"} {
		if strings.Contains(strings.ToLower(r.Header.Get(name)), "prefetch") {
			return false
		}
	}
	return true
}

func referrerOrigin(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
		return ""
	}
	return cleanText((&url.URL{Scheme: parsed.Scheme, Host: parsed.Host}).String(), 2048)
}

func cleanText(value string, length int) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, value)
	characters := []rune(value)
	if len(characters) > length {
		return string(characters[:length])
	}
	return value
}
