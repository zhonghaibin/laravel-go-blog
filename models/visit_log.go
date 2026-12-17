package models

import "time"

type VisitLog struct {
	ID         int64     `json:"id"`
	UserID     *int64    `json:"user_id"`
	Path       string    `json:"path"`
	IPAddress  string    `json:"ip_address"`
	Referrer   string    `json:"referrer"`
	UserAgent  string    `json:"user_agent"`
	StatusCode int       `json:"status_code"`
	DurationMS int64     `json:"duration_ms"`
	VisitedAt  time.Time `json:"visited_at"`
	User       *User     `json:"-" model:"belongs_to"`
}
