package services

import (
	"context"
	"fmt"

	xdb "github.com/example/xdp47/internal/db"
	domain "github.com/example/xdp47/internal/domain"
	oldsched "github.com/example/xdp47/internal/scheduler"
)

// DBScheduler adapts the existing scheduler.StartRollout to the domain
// Scheduler interface. It requires a real DB-backed store.
type DBScheduler struct {
	Store *xdb.Store
}

// startRolloutFn allows tests to replace the scheduler implementation.
var startRolloutFn = func(ctx context.Context, store *xdb.Store, rollout xdb.Rollout, opt oldsched.Options) error {
	return oldsched.StartRollout(ctx, store, rollout, opt)
}

func (s *DBScheduler) Start(ctx context.Context, ro domain.Rollout, opt domain.SchedulerOptions) error {
	if s == nil || s.Store == nil || !s.Store.Enabled {
		return fmt.Errorf("scheduler requires db store")
	}
	conv := oldsched.Options{
		WaveInterval:        opt.WaveInterval,
		HeartbeatGrace:      opt.HeartbeatGrace,
		RequireOK:           opt.RequireOK,
		SkipOffline:         opt.SkipOffline,
		MinSuccessRatio:     opt.MinSuccessRatio,
		MaxFailuresPerWave:  opt.MaxFailuresPerWave,
		AbortOnZeroEligible: opt.AbortOnZeroEligible,
	}

	return startRolloutFn(ctx, s.Store, xdb.Rollout{
		ID:        ro.ID,
		Tenant:    ro.Tenant,
		Artifact:  ro.Artifact,
		Channel:   ro.Channel,
		Selector:  ro.Selector,
		Waves:     ro.Waves,
		Status:    ro.Status,
		CreatedAt: ro.CreatedAt,
		PolicyID:  ro.PolicyID,
	}, conv)
}
