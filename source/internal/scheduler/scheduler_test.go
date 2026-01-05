package scheduler

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	xdb "github.com/example/xdp47/internal/db"
)

type fakeStore struct {
	storeEnabled  bool
	devs          []xdb.Device
	statusUpdates []string
	runs          []string
	applyCalls    []string
	forceError    error
}

func (f *fakeStore) IsEnabled() bool { return f.storeEnabled }

func (f *fakeStore) FilterDevicesBySelector(ctx context.Context, args ...any) ([]xdb.Device, error) {
	_ = ctx
	if f.forceError != nil {
		return nil, f.forceError
	}
	return f.devs, nil
}

func (f *fakeStore) UpdateRolloutStatus(ctx context.Context, args ...any) error {
	_ = ctx
	if len(args) >= 2 {
		if id, ok := args[0].(string); ok {
			if st, ok2 := args[1].(string); ok2 {
				f.statusUpdates = append(f.statusUpdates, id+"|"+st)
			}
		}
	}
	return nil
}

func (f *fakeStore) InsertRolloutRun(ctx context.Context, args ...any) error {
	_ = ctx
	if len(args) >= 3 {
		id, _ := args[0].(string)
		ro, _ := args[1].(string)
		wave, _ := args[2].(int)
		f.runs = append(f.runs, id+"|"+ro+"|"+intToStr(wave))
	}
	return nil
}

func (f *fakeStore) CompleteRolloutRun(ctx context.Context, runID, status string, finished time.Time) error {
	_ = finished
	f.runs = append(f.runs, runID+"|"+status)
	return nil
}

func intToStr(i int) string {
	return fmt.Sprintf("%d", i)
}

func (f *fakeStore) ApplyVersionChannel(ctx context.Context, deviceID, version, channel string) error {
	_ = ctx
	if f.forceError != nil {
		return f.forceError
	}
	f.applyCalls = append(f.applyCalls, deviceID+"|"+version+"|"+channel)
	return nil
}

func TestStartRolloutAbortsOnNoDevices(t *testing.T) {
	store := &fakeStore{storeEnabled: true}
	ro := xdb.Rollout{ID: "ro1", Tenant: "t1", Selector: map[string]string{}, Waves: 1}
	err := StartRollout(context.Background(), store, ro, Options{AbortOnZeroEligible: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.statusUpdates) == 0 || store.statusUpdates[len(store.statusUpdates)-1] != "ro1|failed" {
		t.Fatalf("expected rollout marked failed, got %v", store.statusUpdates)
	}
}

func TestStartRolloutSkipsOfflineWhenConfigured(t *testing.T) {
	now := time.Now().UTC()
	store := &fakeStore{
		storeEnabled: true,
		devs: []xdb.Device{
			{ID: "online", LastSeen: now, Status: "ok"},
			{ID: "offline", LastSeen: now.Add(-10 * time.Minute), Status: "ok"},
		},
	}
	opt := Options{
		WaveInterval:   0,
		HeartbeatGrace: 2 * time.Minute,
		RequireOK:      true,
		SkipOffline:    true,
	}
	ro := xdb.Rollout{ID: "ro2", Tenant: "t1", Selector: map[string]string{}, Waves: 1, Artifact: "a1", Channel: "prod"}
	err := StartRollout(context.Background(), store, ro, opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.applyCalls) != 1 || store.applyCalls[0] != "online|a1|prod" {
		t.Fatalf("expected only online device applied, got %v", store.applyCalls)
	}
}

func TestStartRolloutGatingBySuccessRatio(t *testing.T) {
	now := time.Now().UTC()
	store := &fakeStore{
		storeEnabled: true,
		devs: []xdb.Device{
			{ID: "d1", LastSeen: now, Status: "ok"},
			{ID: "d2", LastSeen: now, Status: "bad"},
		},
	}
	opt := Options{
		WaveInterval:    0,
		HeartbeatGrace:  time.Minute,
		RequireOK:       true,
		SkipOffline:     false,
		MinSuccessRatio: 0.6,
	}
	ro := xdb.Rollout{ID: "ro3", Tenant: "t1", Selector: map[string]string{}, Waves: 1, Artifact: "a1", Channel: "prod"}
	err := StartRollout(context.Background(), store, ro, opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.applyCalls) != 1 {
		t.Fatalf("expected only ok device applied, got %v", store.applyCalls)
	}
	// Gating should fail due to ratio below 0.6 (1 success / 2 eligible = 0.5)
	if len(store.statusUpdates) == 0 || store.statusUpdates[len(store.statusUpdates)-1] != "ro3|failed" {
		t.Fatalf("expected rollout failed by gating, got %v", store.statusUpdates)
	}
}

func TestStartRolloutRespectsAbortOnZeroEligiblePerWave(t *testing.T) {
	store := &fakeStore{
		storeEnabled: true,
		devs:         []xdb.Device{}, // no devices at all
	}
	ro := xdb.Rollout{ID: "ro4", Tenant: "t1", Selector: map[string]string{}, Waves: 2}
	err := StartRollout(context.Background(), store, ro, Options{AbortOnZeroEligible: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.statusUpdates) == 0 || store.statusUpdates[len(store.statusUpdates)-1] != "ro4|failed" {
		t.Fatalf("expected failure with status update, got status=%v", store.statusUpdates)
	}
}

func TestStartRolloutStopOnContextCancel(t *testing.T) {
	now := time.Now().UTC()
	store := &fakeStore{
		storeEnabled: true,
		devs:         []xdb.Device{{ID: "d1", LastSeen: now, Status: "ok"}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := StartRollout(ctx, store, xdb.Rollout{ID: "ro5", Waves: 1}, Options{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
