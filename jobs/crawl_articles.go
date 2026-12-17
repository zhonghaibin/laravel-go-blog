package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

type CrawlArticles struct {
	Token string `json:"token"`
	RunID int64  `json:"run_id"`
}

func (CrawlArticles) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, MaxErrors: 3, Timeout: 45 * time.Second, Backoff: []time.Duration{time.Minute, 2 * time.Minute}}
}

func (job CrawlArticles) Handle(ctx context.Context) error {
	delay, done, err := actions.CrawlStep(ctx, job.RunID, job.Token)
	if err != nil {
		return err
	}
	if !done {
		return queue.Release(max(delay, 500*time.Millisecond))
	}
	return nil
}

func (job CrawlArticles) Failed(ctx context.Context, _ error) error {
	return actions.FailCrawlerRun(ctx, job.RunID, job.Token)
}
