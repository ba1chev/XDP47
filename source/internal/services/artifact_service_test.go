package services

import (
	"context"
	"strings"
	"testing"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
)

func TestArtifactServiceCreateValidatesRequired(t *testing.T) {
	repo := memory.New()
	svc := NewArtifactService(repo, &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}, fakeIDGen{id: "art-1"})

	if _, err := svc.Create(context.Background(), domain.CreateArtifactInput{}); err == nil {
		t.Fatalf("expected error when missing required fields")
	}
}

func TestArtifactServiceCreatePersists(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}
	svc := NewArtifactService(repo, clk, fakeIDGen{id: "art-1"})

	a, err := svc.Create(context.Background(), domain.CreateArtifactInput{
		Tenant: "t1", URI: "http://example/art.tgz", SHA256: strings.Repeat("a", 64), Type: "tgz", Version: "v1",
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if a.ID != "art-1" || a.Tenant != "t1" || a.URI != "http://example/art.tgz" {
		t.Fatalf("artifact fields mismatch: %+v", a)
	}
	if !a.CreatedAt.Equal(clk.now) {
		t.Fatalf("expected CreatedAt %v got %v", clk.now, a.CreatedAt)
	}

	stored, err := repo.GetArtifact(context.Background(), a.ID)
	if err != nil {
		t.Fatalf("get artifact: %v", err)
	}
	if stored.Version != "v1" || stored.Type != "tgz" {
		t.Fatalf("stored artifact mismatch: %+v", stored)
	}
}
