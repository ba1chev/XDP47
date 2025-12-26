package services

import (
	"context"
	"fmt"

	domain "github.com/example/xdp47/internal/domain"
	xdb "github.com/example/xdp47/internal/db"
	oldsched "github.com/example/xdp47/internal/scheduler"
)

// DBScheduler adapts the existing scheduler.StartRollout to the domain
// Scheduler interface. It requires a real DB-backed store.
type DBScheduler struct {
	Store *xdb.Store
}

func (s *DBScheduler) Start(ctx context.Context, ro domain.Rollout, opt domain.SchedulerOptions) error {
	if s == nil || s.Store == nil || !s.Store.Enabled {
		return fmt.Errorf("scheduler requires db store")
	}
	return oldsched.StartRollout(ctx, s.Store, xdb.Rollout{
		ID:        ro.ID,
		Tenant:    ro.Tenant,
		Artifact:  ro.Artifact,
		Channel:   ro.Channel,
		Selector:  ro.Selector,
		Waves:     ro.Waves,
		Status:    ro.Status,
		CreatedAt: ro.CreatedAt,
		PolicyID:  ro.PolicyID,
	}, oldsched.Options{
		WaveInterval:        opt.WaveInterval,
		HeartbeatGrace:      opt.HeartbeatGrace,
		RequireOK:           opt.RequireOK,
		SkipOffline:         opt.SkipOffline,
		MinSuccessRatio:     opt.MinSuccessRatio,
		MaxFailuresPerWave:  opt.MaxFailuresPerWave,
		AbortOnZeroEligible: opt.AbortOnZeroEligible,
	})
}
