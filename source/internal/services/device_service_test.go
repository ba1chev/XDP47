package services

import (
    "context"
    "testing"
    "time"

    domain "github.com/example/xdp47/internal/domain"
    "github.com/example/xdp47/internal/infra/memory"
)

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }

type fakeIDGen struct{ id string }

func (f fakeIDGen) NewID(prefix string) string {
    _ = prefix
    return f.id
}

type nopLogger struct{}

func (nopLogger) Infof(string, ...any)  {}
func (nopLogger) Errorf(string, ...any) {}

func TestDeviceServiceClaimUsesLocationAndConvertsLabels(t *testing.T) {
    repo := memory.New()
    clk := &fakeClock{now: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC)}
    svc := NewDeviceService(repo, clk, fakeIDGen{id: "dev-generated"}, nopLogger{})

    in := domain.ClaimInput{
        Tenant:   "tenantA",
        Labels:   map[string]interface{}{"role": "kiosk", "flag": true, "count": 5},
        Location: "store-01",
        Version:  "v1",
        Channel:  "canary",
    }

    dev, err := svc.Claim(context.Background(), in)
    if err != nil {
        t.Fatalf("claim error: %v", err)
    }

    if dev.ID != "store-01" {
        t.Fatalf("expected id from location, got %s", dev.ID)
    }
    if dev.Tenant != in.Tenant || dev.Location != in.Location || dev.Version != in.Version || dev.Channel != in.Channel {
        t.Fatalf("device fields not propagated correctly: %+v", dev)
    }
    if dev.Status != "unknown" {
        t.Fatalf("expected status 'unknown', got %s", dev.Status)
    }
    if !dev.LastSeen.Equal(clk.now) {
        t.Fatalf("expected LastSeen %v, got %v", clk.now, dev.LastSeen)
    }
    if dev.Labels["flag"] != "true" || dev.Labels["count"] != "5" || dev.Labels["role"] != "kiosk" {
        t.Fatalf("labels not stringified correctly: %+v", dev.Labels)
    }

    rows, _ := repo.ListDevices(context.Background())
    if len(rows) != 1 || rows[0].ID != dev.ID {
        t.Fatalf("expected device persisted in repo, got %v", rows)
    }
}

func TestDeviceServiceClaimGeneratesIDWhenLocationMissing(t *testing.T) {
    repo := memory.New()
    clk := &fakeClock{now: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC)}
    svc := NewDeviceService(repo, clk, fakeIDGen{id: "dev-123"}, nopLogger{})

    dev, err := svc.Claim(context.Background(), domain.ClaimInput{Tenant: "t1"})
    if err != nil {
        t.Fatalf("claim error: %v", err)
    }
    if dev.ID != "dev-123" {
        t.Fatalf("expected generated id, got %s", dev.ID)
    }
}

func TestDeviceServiceHeartbeatDefaultsStatusAndTimestamp(t *testing.T) {
    repo := memory.New()
    clk := &fakeClock{now: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC)}
    svc := NewDeviceService(repo, clk, fakeIDGen{id: "dev-1"}, nopLogger{})

    // Seed a device
    dev, err := svc.Claim(context.Background(), domain.ClaimInput{Tenant: "t1", Location: "dev-1"})
    if err != nil {
        t.Fatalf("seed claim error: %v", err)
    }

    // Advance clock for heartbeat
    clk.now = clk.now.Add(5 * time.Minute)

    if err := svc.Heartbeat(context.Background(), domain.HeartbeatInput{DeviceID: dev.ID}); err != nil {
        t.Fatalf("heartbeat error: %v", err)
    }

    rows, _ := repo.ListDevices(context.Background())
    if len(rows) != 1 {
        t.Fatalf("expected 1 device, got %d", len(rows))
    }
    if rows[0].Status != "ok" {
        t.Fatalf("expected status ok, got %s", rows[0].Status)
    }
    if !rows[0].LastSeen.Equal(clk.now) {
        t.Fatalf("expected LastSeen %v, got %v", clk.now, rows[0].LastSeen)
    }
}

