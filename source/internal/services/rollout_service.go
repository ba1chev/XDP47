package services

import (
	"context"
	"fmt"
	"time"

	domain "github.com/example/xdp47/internal/domain"
)

type RolloutService struct {
	Rollouts domain.RolloutRepo
	Devices  domain.DeviceRepo
	Policies domain.PolicyRepo
	Sched    domain.Scheduler
	Clock    domain.Clock
	IDGen    domain.IDGenerator
	Logger   domain.Logger

	DefaultOpts domain.SchedulerOptions
}

func NewRolloutService(ro domain.RolloutRepo, dev domain.DeviceRepo, pol domain.PolicyRepo, sched domain.Scheduler, clk domain.Clock, ids domain.IDGenerator, log domain.Logger, opt domain.SchedulerOptions) *RolloutService {
	return &RolloutService{
		Rollouts:    ro,
		Devices:     dev,
		Policies:    pol,
		Sched:       sched,
		Clock:       clk,
		IDGen:       ids,
		Logger:      log,
		DefaultOpts: opt,
	}
}

func (s *RolloutService) List(ctx context.Context, tenant string) ([]domain.Rollout, error) {
	return s.Rollouts.ListRollouts(ctx, tenant)
}

func (s *RolloutService) Create(ctx context.Context, in domain.CreateRolloutInput) (domain.Rollout, error) {
	if in.Tenant == "" {
		return domain.Rollout{}, fmt.Errorf("tenant required")
	}
	if in.Waves <= 0 {
		in.Waves = 1
	}
	if in.Selector == nil {
		in.Selector = map[string]string{}
	}
	r := domain.Rollout{
		ID:        s.IDGen.NewID("ro"),
		Tenant:    in.Tenant,
		Artifact:  in.Artifact,
		Channel:   in.Channel,
		Selector:  in.Selector,
		Waves:     in.Waves,
		Status:    "draft",
		CreatedAt: s.Clock.Now(),
		PolicyID:  in.PolicyID,
	}
	return r, s.Rollouts.CreateRollout(ctx, r)
}

func (s *RolloutService) Start(ctx context.Context, id string) (context.CancelFunc, error) {
	ro, err := s.Rollouts.GetRollout(ctx, id)
	if err != nil {
		return nil, err
	}
	opt := s.DefaultOpts
	if ro.PolicyID != "" && s.Policies != nil {
		if p, err := s.Policies.GetPolicy(ctx, ro.PolicyID); err == nil {
			if p.Tenant != "" && p.Tenant != ro.Tenant {
				return nil, fmt.Errorf("policy belongs to tenant %q, rollout is for %q", p.Tenant, ro.Tenant)
			}
			opt.RequireOK = p.RequireOK
			opt.SkipOffline = p.SkipOffline
			opt.HeartbeatGrace = time.Duration(p.GraceSeconds) * time.Second
			opt.MinSuccessRatio = p.MinSuccessRatio
			opt.MaxFailuresPerWave = p.MaxFailuresPerWave
			opt.AbortOnZeroEligible = p.AbortOnZeroEligible
		}
	}
	// Use background context so request cancellation does not stop the scheduler.
	runCtx, cancel := context.WithCancel(context.Background())
	go func() {
		_ = s.Sched.Start(runCtx, ro, opt)
	}()
	return cancel, nil
}

func (s *RolloutService) Retry(ctx context.Context, id string) (domain.Rollout, context.CancelFunc, error) {
	old, err := s.Rollouts.GetRollout(ctx, id)
	if err != nil {
		return domain.Rollout{}, nil, err
	}
	newID := s.IDGen.NewID("ro")
	rec := domain.Rollout{
		ID:        newID,
		Tenant:    old.Tenant,
		Artifact:  old.Artifact,
		Channel:   old.Channel,
		Selector:  old.Selector,
		Waves:     old.Waves,
		Status:    "draft",
		CreatedAt: s.Clock.Now(),
		PolicyID:  old.PolicyID,
	}
	if err := s.Rollouts.CreateRollout(ctx, rec); err != nil {
		return domain.Rollout{}, nil, err
	}
	c, err := s.Start(ctx, rec.ID)
	return rec, c, err
}

func (s *RolloutService) Abort(ctx context.Context, id string) error {
	now := s.Clock.Now()
	return s.Rollouts.UpdateRolloutStatus(ctx, id, "aborted", &now)
}

func (s *RolloutService) Simulate(ctx context.Context, id string, waves int) ([]domain.WavePlan, int, error) {
	if waves <= 0 {
		waves = 1
	}
	ro, err := s.Rollouts.GetRollout(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	list, err := s.Devices.FilterDevicesBySelector(ctx, ro.Tenant, ro.Selector)
	if err != nil {
		return nil, 0, err
	}
	buckets := make([][]string, waves)
	for i, d := range list {
		buckets[i%waves] = append(buckets[i%waves], d.ID)
	}
	plan := make([]domain.WavePlan, 0, waves)
	for i := 0; i < waves; i++ {
		plan = append(plan, domain.WavePlan{Index: i + 1, DeviceIDs: buckets[i]})
	}
	return plan, len(list), nil
}

func (s *RolloutService) Runs(ctx context.Context, id string) ([]domain.RolloutRun, error) {
	return s.Rollouts.ListRolloutRuns(ctx, id)
}
