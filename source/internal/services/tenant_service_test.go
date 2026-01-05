package services

import (
	"context"
	"testing"
	"time"

	"github.com/example/xdp47/internal/infra/memory"
)

func TestTenantServiceCreateGeneratesIDAndPersists(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 12, 10, 0, 0, 0, time.UTC)}
	svc := NewTenantService(repo, clk, fakeIDGen{id: "tenant-1"})

	tn, err := svc.Create(context.Background(), "Retail", "")
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if tn.ID != "tenant-1" || tn.Name != "Retail" {
		t.Fatalf("tenant fields mismatch: %+v", tn)
	}
	if !tn.CreatedAt.Equal(clk.now) {
		t.Fatalf("expected CreatedAt %v got %v", clk.now, tn.CreatedAt)
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("list tenants: %v", err)
	}
	if len(list) != 1 || list[0].ID != tn.ID {
		t.Fatalf("unexpected list: %+v", list)
	}
	if list[0].Settings == nil {
		t.Fatalf("settings should be initialized")
	}
}

func TestTenantServiceCreateUsesProvidedID(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 12, 10, 0, 0, 0, time.UTC)}
	svc := NewTenantService(repo, clk, fakeIDGen{id: "tenant-gen"})

	tn, err := svc.Create(context.Background(), "X", "custom-id")
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if tn.ID != "custom-id" {
		t.Fatalf("expected provided id, got %s", tn.ID)
	}
}
