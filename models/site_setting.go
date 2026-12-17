package models

import "time"

type SiteSetting struct {
	ShowActiveUsers          bool      `json:"show_active_users" db:",default"`
	ShowPopularPosts         bool      `json:"show_popular_posts" db:",default"`
	ShowLatestComments       bool      `json:"show_latest_comments" db:",default"`
	RequireEmailVerification bool      `json:"require_email_verification"`
	CommentsEnabled          bool      `json:"comments_enabled" db:",default"`
	CommentsRequireApproval  bool      `json:"comments_require_approval" db:",default"`
	ID                       int64     `json:"id"`
	Name                     string    `json:"name"`
	Description              string    `json:"description"`
	Image                    string    `json:"image"`
	Indexable                bool      `json:"indexable"`
	FooterText               string    `json:"footer_text"`
	RegistrationOpen         bool      `json:"registration_open"`
	Configured               bool      `json:"-"`
	Version                  int64     `json:"version"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}
