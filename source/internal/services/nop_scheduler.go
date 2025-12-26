package services

import (
	"context"

	domain "github.com/example/xdp47/internal/domain"
)

// NopScheduler is a fallback scheduler that immediately marks rollouts as
// completed for in-memory/dev usage.
type NopScheduler struct{}

func (NopScheduler) Start(ctx context.Context, ro domain.Rollout, opt domain.SchedulerOptions) error {
	_ = ctx
	_ = ro
	_ = opt
	return nil
}
