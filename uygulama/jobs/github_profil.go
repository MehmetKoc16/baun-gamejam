package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/services"
)

type RefreshGitHubProfile struct {
	EventID       int64
	ApplicationID int64
}

func (RefreshGitHubProfile) JobName() string {
	return "github.profil_yenile"
}

func (RefreshGitHubProfile) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, 30 * time.Second},
		Timeout: 15 * time.Second,
	}
}

func (j RefreshGitHubProfile) Handle(ctx context.Context) error {
	return services.From(ctx).Degerlendirme.FetchGitHubProfile(ctx, j.EventID, j.ApplicationID)
}
