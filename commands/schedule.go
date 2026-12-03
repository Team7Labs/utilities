package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-short-links", PruneShortLinks).EveryFiveMinutes()
}

// PruneShortLinks deletes short links that were never visited within their 24-hour lifetime.
func PruneShortLinks(ctx context.Context) error {
	_, err := actions.PruneExpiredShortLinks(ctx)

	return err
}
