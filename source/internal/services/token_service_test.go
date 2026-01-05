package services

import (
	"context"
	"testing"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
)

func TestTokenServiceCreateGeneratesIDAndStores(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}
	svc := NewTokenService(repo, clk, fakeIDGen{id: "tok-1"})

	tok, err := svc.Create(context.Background(), domain.CreateTokenInput{
		Tenant: "t1",
		Name:   "api",
		Scopes: []string{"rollouts:write", "devices:write"},
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if tok.ID != "tok-1" || tok.Tenant != "t1" || tok.Name != "api" {
		t.Fatalf("token fields mismatch: %+v", tok)
	}
	if len(tok.Scopes) != 2 {
		t.Fatalf("scopes not propagated: %+v", tok.Scopes)
	}
	if !tok.CreatedAt.Equal(clk.now) {
		t.Fatalf("expected CreatedAt %v got %v", clk.now, tok.CreatedAt)
	}

	// memory store keeps raw id as key; Find should work with raw
	stored, err := repo.FindToken(context.Background(), tok.ID)
	if err != nil {
		t.Fatalf("find token: %v", err)
	}
	if stored.Name != "api" || stored.Tenant != "t1" {
		t.Fatalf("stored token mismatch: %+v", stored)
	}
}

func TestTokenServiceCreateUsesProvidedID(t *testing.T) {
	repo := memory.New()
	clk := &fakeClock{now: time.Date(2024, 11, 10, 9, 0, 0, 0, time.UTC)}
	svc := NewTokenService(repo, clk, fakeIDGen{id: "tok-generated"})

	tok, err := svc.Create(context.Background(), domain.CreateTokenInput{
		ID:     "custom-id",
		Tenant: "t2",
		Name:   "custom",
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	if tok.ID != "custom-id" {
		t.Fatalf("expected provided id, got %s", tok.ID)
	}
}
