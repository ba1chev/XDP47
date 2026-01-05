package services

import (
	"context"
	"testing"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
)

// Property-like checks on label stringification and heartbeat overwrite behaviour.
func TestDeviceServiceLabelStringificationAndHeartbeatOverride(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 12, 10, 0, 0, 0, time.UTC)}
	svc := NewDeviceService(repo, clk, fakeIDGen{id: "dev-prop"}, nopLogger{})

	dev, err := svc.Claim(context.Background(), domain.ClaimInput{
		Tenant: "t1",
		Labels: map[string]interface{}{
			"bool":   false,
			"number": 123,
			"float":  3.14,
			"slice":  []any{"a", 1},
		},
	})
	if err != nil {
		t.Fatalf("claim error: %v", err)
	}
	if dev.Labels["bool"] != "false" || dev.Labels["number"] != "123" || dev.Labels["float"] == "" {
		t.Fatalf("labels not stringified: %+v", dev.Labels)
	}

	// Set explicit status/time
	ts := clk.now.Add(2 * time.Minute)
	if err := svc.Heartbeat(context.Background(), domain.HeartbeatInput{DeviceID: dev.ID, Status: "warn", TS: &ts}); err != nil {
		t.Fatalf("heartbeat error: %v", err)
	}
	rows, _ := repo.ListDevices(context.Background())
	if len(rows) != 1 {
		t.Fatalf("expected 1 device, got %d", len(rows))
	}
	if rows[0].Status != "warn" {
		t.Fatalf("expected status warn, got %s", rows[0].Status)
	}
	if !rows[0].LastSeen.Equal(ts) {
		t.Fatalf("expected LastSeen %v got %v", ts, rows[0].LastSeen)
	}
}
