package services

import (
	"context"
	"sort"
	"testing"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
)

type captureScheduler struct {
	roCh  chan domain.Rollout
	optCh chan domain.SchedulerOptions
}

func newCaptureScheduler() *captureScheduler {
	return &captureScheduler{
		roCh:  make(chan domain.Rollout, 1),
		optCh: make(chan domain.SchedulerOptions, 1),
	}
}

func (c *captureScheduler) Start(ctx context.Context, ro domain.Rollout, opt domain.SchedulerOptions) error {
	_ = ctx
	select {
	case c.roCh <- ro:
	default:
	}
	select {
	case c.optCh <- opt:
	default:
	}
	return nil
}

func TestRolloutServiceCreateAppliesDefaultsAndPersists(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, clk, fakeIDGen{id: "ro-1"}, nopLogger{}, domain.SchedulerOptions{})

	rec, err := svc.Create(context.Background(), domain.CreateRolloutInput{
		Tenant:   "t1",
		Artifact: "art-1",
		Channel:  "canary",
		Waves:    0, // defaulted to 1
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if rec.ID != "ro-1" {
		t.Fatalf("expected generated id ro-1, got %s", rec.ID)
	}
	if rec.Status != "draft" || rec.Waves != 1 {
		t.Fatalf("expected draft status and waves=1, got status=%s waves=%d", rec.Status, rec.Waves)
	}
	if !rec.CreatedAt.Equal(clk.now) {
		t.Fatalf("expected CreatedAt=%v got %v", clk.now, rec.CreatedAt)
	}
	stored, err := repo.GetRollout(context.Background(), rec.ID)
	if err != nil {
		t.Fatalf("stored rollout missing: %v", err)
	}
	if stored.ID != rec.ID || stored.Artifact != "art-1" || stored.Channel != "canary" {
		t.Fatalf("stored rollout mismatch: %+v", stored)
	}
	if stored.Selector == nil || len(stored.Selector) != 0 {
		t.Fatalf("expected empty selector, got %+v", stored.Selector)
	}
}

func TestRolloutServiceStartRejectsPolicyFromOtherTenant(t *testing.T) {
	repo := memory.New()
	pol := domain.Policy{
		ID:        "pol-other",
		Tenant:    "t2",
		Name:      "foreign",
		CreatedAt: time.Now(),
	}
	if err := repo.CreatePolicy(context.Background(), pol); err != nil {
		t.Fatal(err)
	}
	ro := domain.Rollout{
		ID:        "ro-bad-pol",
		Tenant:    "t1",
		PolicyID:  pol.ID,
		Status:    "draft",
		CreatedAt: time.Now(),
	}
	if err := repo.CreateRollout(context.Background(), ro); err != nil {
		t.Fatal(err)
	}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, &fakeClock{}, fakeIDGen{id: "x"}, nopLogger{}, domain.SchedulerOptions{})
	_, err := svc.Start(context.Background(), ro.ID)
	if err == nil {
		t.Fatal("expected error when policy tenant differs from rollout tenant")
	}
}

func TestRolloutServiceStartPassesPolicyOverrides(t *testing.T) {
	repo := memory.New()
	pol := domain.Policy{
		ID:                  "pol-1",
		Tenant:              "t1",
		Name:                "strict",
		RequireOK:           true,
		SkipOffline:         false,
		GraceSeconds:        120,
		MinSuccessRatio:     0.9,
		MaxFailuresPerWave:  1,
		AbortOnZeroEligible: true,
		CreatedAt:           time.Now(),
	}
	if err := repo.CreatePolicy(context.Background(), pol); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
	ro := domain.Rollout{
		ID:        "ro-pol",
		Tenant:    "t1",
		Artifact:  "art",
		Channel:   "prod",
		Selector:  map[string]string{},
		Waves:     2,
		Status:    "draft",
		CreatedAt: time.Now(),
		PolicyID:  pol.ID,
	}
	if err := repo.CreateRollout(context.Background(), ro); err != nil {
		t.Fatalf("seed rollout: %v", err)
	}

	capSched := newCaptureScheduler()
	svc := NewRolloutService(repo, repo, repo, capSched, &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}, fakeIDGen{id: "ro-x"}, nopLogger{}, domain.SchedulerOptions{
		WaveInterval:        8 * time.Second,
		HeartbeatGrace:      2 * time.Minute,
		RequireOK:           false,
		SkipOffline:         true,
		MinSuccessRatio:     0,
		MaxFailuresPerWave:  0,
		AbortOnZeroEligible: false,
	})

	if _, err := svc.Start(context.Background(), ro.ID); err != nil {
		t.Fatalf("start error: %v", err)
	}

	var calledRo domain.Rollout
	select {
	case calledRo = <-capSched.roCh:
	case <-time.After(2 * time.Second):
		t.Fatalf("scheduler not invoked")
	}
	var opts domain.SchedulerOptions
	select {
	case opts = <-capSched.optCh:
	case <-time.After(2 * time.Second):
		t.Fatalf("scheduler options not captured")
	}

	if calledRo.ID != ro.ID || calledRo.PolicyID != pol.ID {
		t.Fatalf("scheduler got wrong rollout: %+v", calledRo)
	}
	if !opts.RequireOK || opts.SkipOffline || opts.HeartbeatGrace != 120*time.Second {
		t.Fatalf("policy overrides not applied: %+v", opts)
	}
	if opts.MinSuccessRatio != 0.9 || opts.MaxFailuresPerWave != 1 || !opts.AbortOnZeroEligible {
		t.Fatalf("policy thresholds not applied: %+v", opts)
	}
}

func TestRolloutServiceAbortMarksAborted(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, clk, fakeIDGen{id: "ro-2"}, nopLogger{}, domain.SchedulerOptions{})

	ro := domain.Rollout{
		ID:        "ro-2",
		Tenant:    "t1",
		Status:    "running",
		CreatedAt: clk.now,
	}
	if err := repo.CreateRollout(context.Background(), ro); err != nil {
		t.Fatalf("seed rollout: %v", err)
	}

	if err := svc.Abort(context.Background(), ro.ID); err != nil {
		t.Fatalf("abort error: %v", err)
	}
	stored, err := repo.GetRollout(context.Background(), ro.ID)
	if err != nil {
		t.Fatalf("get rollout: %v", err)
	}
	if stored.Status != "aborted" {
		t.Fatalf("expected status aborted, got %s", stored.Status)
	}
	if stored.Finished == nil {
		t.Fatalf("expected finished timestamp set")
	}
}

func TestRolloutServiceSimulateReturnsAllDevices(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, clk, fakeIDGen{id: "ro-3"}, nopLogger{}, domain.SchedulerOptions{})

	ids := []string{"d1", "d2", "d3", "d4", "d5"}
	for _, id := range ids {
		err := repo.UpsertDevice(context.Background(), domain.Device{ID: id, Tenant: "t1"})
		if err != nil {
			t.Fatalf("seed device %s: %v", id, err)
		}
	}
	ro := domain.Rollout{
		ID:        "ro-3",
		Tenant:    "t1",
		Selector:  map[string]string{},
		Waves:     3,
		Status:    "draft",
		CreatedAt: clk.now,
	}
	if err := repo.CreateRollout(context.Background(), ro); err != nil {
		t.Fatalf("seed rollout: %v", err)
	}

	plan, total, err := svc.Simulate(context.Background(), "ro-3", 3)
	if err != nil {
		t.Fatalf("simulate error: %v", err)
	}
	if total != len(ids) {
		t.Fatalf("expected total=%d got %d", len(ids), total)
	}
	if len(plan) != 3 {
		t.Fatalf("expected 3 waves, got %d", len(plan))
	}
	gotIDs := make([]string, 0, total)
	for _, w := range plan {
		gotIDs = append(gotIDs, w.DeviceIDs...)
	}
	sort.Strings(gotIDs)
	sort.Strings(ids)
	if len(gotIDs) != len(ids) {
		t.Fatalf("plan devices count mismatch: %v", gotIDs)
	}
	for i := range ids {
		if gotIDs[i] != ids[i] {
			t.Fatalf("expected device %s in plan, got %s", ids[i], gotIDs[i])
		}
	}
}

func TestRolloutServiceSimulateUsesTenantAndSelector(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, clk, fakeIDGen{id: "ro-sel"}, nopLogger{}, domain.SchedulerOptions{})

	if err := repo.UpsertDevice(context.Background(), domain.Device{
		ID: "d-match", Tenant: "t1", Labels: map[string]string{"role": "kiosk"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertDevice(context.Background(), domain.Device{
		ID: "d-wrong-label", Tenant: "t1", Labels: map[string]string{"role": "server"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertDevice(context.Background(), domain.Device{
		ID: "d-other-tenant", Tenant: "t2", Labels: map[string]string{"role": "kiosk"},
	}); err != nil {
		t.Fatal(err)
	}

	ro := domain.Rollout{
		ID:        "ro-sel",
		Tenant:    "t1",
		Selector:  map[string]string{"role": "kiosk"},
		Waves:     1,
		Status:    "draft",
		CreatedAt: clk.now,
	}
	if err := repo.CreateRollout(context.Background(), ro); err != nil {
		t.Fatal(err)
	}

	plan, total, err := svc.Simulate(context.Background(), "ro-sel", 2)
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	if total != 1 {
		t.Fatalf("expected total 1 matching device, got %d", total)
	}
	if len(plan) != 2 || len(plan[0].DeviceIDs) != 1 || plan[0].DeviceIDs[0] != "d-match" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if len(plan[1].DeviceIDs) != 0 {
		t.Fatalf("second wave should be empty, got %+v", plan[1].DeviceIDs)
	}
}

func TestRolloutServiceSimulateUnknownRollout(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 5, 8, 0, 0, 0, time.UTC)}
	svc := NewRolloutService(repo, repo, repo, NopScheduler{}, clk, fakeIDGen{id: "ro-x"}, nopLogger{}, domain.SchedulerOptions{})

	_, _, err := svc.Simulate(context.Background(), "missing", 1)
	if err == nil {
		t.Fatal("expected error for unknown rollout id")
	}
}
