package visitlogs

import (
	"net/netip"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/support/adminaccess"
)

type Filters struct {
	Path    string `json:"path"`
	IP      string `json:"ip"`
	Visitor string `json:"visitor"`
	Status  string `json:"status"`
	From    string `json:"from"`
	To      string `json:"to"`
}

type Stats struct {
	Views       int64 `json:"views"`
	IPCount     int64 `json:"ips"`
	MemberViews int64 `json:"member_views"`
	Errors      int64 `json:"errors"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminPermissionRequired(adminPermission(r))); err != nil {
		return adminaccess.Failure(r, err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return adminaccess.Failure(r, err)
	}
	failed, err := validation.Validate(r,
		&filters,
		rule.Field(&filters.Path, rule.Max(200).Message(lang.Text("validation.max.string")), rule.NotRegex(`[\x00-\x1f\x7f]`).Message(lang.Text("validation.not_regex"))).Label(lang.Text("attributes.path")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.IP, rule.Max(45).Message(lang.Text("validation.max.string")), rule.IP.Message(lang.Text("validation.ip"))).Label(lang.Text("attributes.ip")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Visitor, rule.In("guest", "member").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.visitor")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.Status, rule.In("2xx", "3xx", "4xx", "5xx").Message(lang.Text("validation.in"))).Label(lang.Text("attributes.status")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.From, rule.DateFormat(time.DateOnly).Message(lang.Text("validation.date_format"))).Label(lang.Text("attributes.from")).Invalid(lang.Text("validation.invalid")),
		rule.Field(&filters.To, rule.DateFormat(time.DateOnly).Message(lang.Text("validation.date_format"))).Label(lang.Text("attributes.to")).Invalid(lang.Text("validation.invalid")),
	)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}
	if filters.From != "" && filters.To != "" && filters.From > filters.To {
		return web.Invalid("to", lang.Text("visits.date_order"))
	}
	if filters.IP != "" {
		address, err := netip.ParseAddr(filters.IP)
		if err != nil {
			return web.Invalid("ip", lang.Text("visits.ip_invalid"))
		}
		filters.IP = address.Unmap().String()
	}
	query := db.Table("visit_logs")
	if filters.Path != "" {
		query = query.WhereLike("path", "%"+strings.TrimSpace(filters.Path)+"%", false)
	}
	if filters.IP != "" {
		query = query.WhereEq("ip_address", filters.IP)
	}
	if filters.Visitor == "guest" {
		query = query.WhereNull("user_id")
	} else if filters.Visitor == "member" {
		query = query.WhereNotNull("user_id")
	}
	if filters.Status != "" {
		minimum := int(filters.Status[0]-'0') * 100
		query = query.WhereGe("status_code", minimum).WhereLt("status_code", minimum+100)
	}
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return web.Fail(err)
	}
	if filters.From != "" {
		start, err := time.ParseInLocation(time.DateOnly, filters.From, location)
		if err != nil {
			return web.Invalid("from", lang.Text("visits.from_invalid"))
		}
		query = query.WhereGe("visited_at", start.UTC())
	}
	if filters.To != "" {
		end, err := time.ParseInLocation(time.DateOnly, filters.To, location)
		if err != nil {
			return web.Invalid("to", lang.Text("visits.to_invalid"))
		}
		query = query.WhereLt("visited_at", end.AddDate(0, 0, 1).UTC())
	}
	stats, err := query.SelectRaw(`COUNT(*) AS views, COUNT(DISTINCT NULLIF(ip_address, '')) AS ip_count,
        COUNT(user_id) AS member_views, COUNT(CASE WHEN status_code >= 400 THEN 1 END) AS errors`).First[Stats](r)
	if err != nil {
		return web.Fail(err)
	}
	records, err := model.Query[models.VisitLog]().WhereIn("id", query.Select("id")).With("user").
		OrderByDesc("visited_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	params := url.Values{"path": {filters.Path}, "ip": {filters.IP}, "visitor": {filters.Visitor}, "status": {filters.Status}, "from": {filters.From}, "to": {filters.To}}
	page := records.Appends(params).Map(func(visit models.VisitLog) map[string]any {
		var user any
		if visit.User != nil {
			user = models.PublicMember{ID: visit.User.ID, Name: visit.User.Name, AvatarURL: visit.User.AvatarURL}
		}
		return map[string]any{"id": visit.ID, "path": visit.Path, "ip_address": visit.IPAddress,
			"referrer": visit.Referrer, "user_agent": visit.UserAgent, "status_code": visit.StatusCode,
			"duration_ms": visit.DurationMS, "visited_at": visit.VisitedAt, "user": user}
	})
	props := inertia.Props{"visits": page, "filters": filters, "stats": stats}
	if r.ExpectsJSON() {
		return web.JSON(props)
	}
	head.Merge(r, head.Head{Title: lang.Text("titles.visits")})
	return inertia.Render("Admin/Visits", props)
}

func adminPermission(r *web.Request) string {
	if r.Method == "GET" || r.Method == "HEAD" {
		return "visits.view"
	}
	return "visits.manage"
}
