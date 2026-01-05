package services

import (
	"context"
	"errors"
	"testing"
	"time"

	xdb "github.com/example/xdp47/internal/db"
	domain "github.com/example/xdp47/internal/domain"
	xdbsched "github.com/example/xdp47/internal/scheduler"
)

func TestDBSchedulerRequiresEnabledStore(t *testing.T) {
	sched := &DBScheduler{Store: &xdb.Store{Enabled: false}}
	err := sched.Start(context.Background(), domain.Rollout{}, domain.SchedulerOptions{})
	if err == nil {
		t.Fatalf("expected error when store disabled")
	}
}

func TestDBSchedulerDelegatesToStartRollout(t *testing.T) {
	sched := &DBScheduler{Store: &xdb.Store{Enabled: true}}

	ro := domain.Rollout{
		ID:        "ro1",
		Tenant:    "t1",
		Artifact:  "a1",
		Channel:   "prod",
		Selector:  map[string]string{},
		Waves:     1,
		Status:    "draft",
		CreatedAt: time.Now(),
	}

	// Replace global scheduler.StartRollout by temporarily shadowing with a stub
	orig := startRolloutFn
	defer func() { startRolloutFn = orig }()
	startRolloutFn = func(ctx context.Context, store *xdb.Store, rollout xdb.Rollout, opt xdbsched.Options) error {
		if !store.Enabled {
			return errors.New("store disabled")
		}
		if rollout.ID != ro.ID || opt.WaveInterval != (2*time.Second) {
			return errors.New("bad args")
		}
		return nil
	}

	err := sched.Start(context.Background(), ro, domain.SchedulerOptions{WaveInterval: 2 * time.Second})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
