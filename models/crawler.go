package models

import (
	"time"

	"go.laravel.com/db"

	"app/support/crawler"
)

const (
	CrawlQueued    = "queued"
	CrawlRunning   = "running"
	CrawlCompleted = "completed"
	CrawlPartial   = "partial"
	CrawlFailed    = "failed"
	CrawlCanceled  = "canceled"
)

type CrawlerSource struct {
	ID        int64                  `json:"id"`
	Name      string                 `json:"name"`
	Rules     db.JSON[crawler.Rules] `json:"rules"`
	Enabled   bool                   `json:"enabled"`
	Version   int64                  `json:"version" db:",default"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type CrawlLog struct {
	URL     string `json:"url"`
	Message string `json:"message"`
}

type CrawlerRun struct {
	ID              int64                  `json:"id"`
	SourceID        int64                  `json:"source_id"`
	RequestedBy     *int64                 `json:"requested_by"`
	Rules           db.JSON[crawler.Rules] `json:"rules"`
	State           db.JSON[crawler.State] `json:"-"`
	Status          string                 `json:"status"`
	PagesCount      int                    `json:"pages_count"`
	ProcessedCount  int                    `json:"processed_count"`
	SavedCount      int                    `json:"saved_count"`
	SkippedCount    int                    `json:"skipped_count"`
	FailedCount     int                    `json:"failed_count"`
	DiscoveredCount int                    `json:"discovered_count"`
	ErrorMessage    string                 `json:"error_message"`
	Logs            db.JSON[[]CrawlLog]    `json:"logs"`
	DispatchToken   string                 `json:"-"`
	LeaseToken      string                 `json:"-"`
	LeaseExpiresAt  *time.Time             `json:"-"`
	AvailableAt     time.Time              `json:"available_at"`
	StartedAt       *time.Time             `json:"started_at"`
	FinishedAt      *time.Time             `json:"finished_at"`
	Version         int64                  `json:"version" db:",default"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

func (run CrawlerRun) Active() bool { return run.Status == CrawlQueued || run.Status == CrawlRunning }

type CrawledArticle struct {
	ID         int64      `json:"id"`
	SourceID   int64      `json:"source_id"`
	RunID      int64      `json:"run_id"`
	SourceURL  string     `json:"source_url"`
	URLHash    string     `json:"-"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	Summary    string     `json:"summary"`
	PostID     *int64     `json:"post_id"`
	ImportedAt *time.Time `json:"imported_at"`
	Version    int64      `json:"version" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
