package services

import (
	"context"
	"testing"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
)

func TestPolicyServiceCreateDefaultsWhenNil(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}
	svc := NewPolicyService(repo, clk, fakeIDGen{id: "pol-1"})

	p, err := svc.Create(context.Background(), domain.CreatePolicyInput{
		Tenant: "t1",
		Name:   "defaults",
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if p.ID != "pol-1" {
		t.Fatalf("expected id pol-1, got %s", p.ID)
	}
	if p.Tenant != "t1" || p.Name != "defaults" {
		t.Fatalf("tenant/name mismatch: %+v", p)
	}
	if !p.RequireOK || p.SkipOffline || p.GraceSeconds != 90 || p.MinSuccessRatio != 0.8 || p.MaxFailuresPerWave != 0 || !p.AbortOnZeroEligible {
		t.Fatalf("defaults not applied: %+v", p)
	}
	if !p.CreatedAt.Equal(clk.now) {
		t.Fatalf("expected CreatedAt %v got %v", clk.now, p.CreatedAt)
	}
}

func TestPolicyServiceCreateAppliesOverrides(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}
	svc := NewPolicyService(repo, clk, fakeIDGen{id: "pol-2"})

	requireOK := false
	skipOffline := true
	grace := 30
	minRatio := 0.5
	maxFail := 2
	abortZero := false

	p, err := svc.Create(context.Background(), domain.CreatePolicyInput{
		Tenant:              "t1",
		Name:                "custom",
		RequireOK:           &requireOK,
		SkipOffline:         &skipOffline,
		GraceSeconds:        &grace,
		MinSuccessRatio:     &minRatio,
		MaxFailuresPerWave:  &maxFail,
		AbortOnZeroEligible: &abortZero,
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if p.RequireOK != requireOK || p.SkipOffline != skipOffline || p.GraceSeconds != grace ||
		p.MinSuccessRatio != minRatio || p.MaxFailuresPerWave != maxFail || p.AbortOnZeroEligible != abortZero {
		t.Fatalf("overrides not applied: %+v", p)
	}
}
