package services

import (
	"context"
	"fmt"

	domain "github.com/example/xdp47/internal/domain"
)

type TenantService struct {
	Repo  domain.TenantRepo
	Clock domain.Clock
	IDGen domain.IDGenerator
}

func NewTenantService(repo domain.TenantRepo, clk domain.Clock, ids domain.IDGenerator) *TenantService {
	return &TenantService{Repo: repo, Clock: clk, IDGen: ids}
}

func (s *TenantService) List(ctx context.Context) ([]domain.Tenant, error) {
	return s.Repo.ListTenants(ctx)
}

func (s *TenantService) Create(ctx context.Context, name string, id string) (domain.Tenant, error) {
	if name == "" {
		return domain.Tenant{}, fmt.Errorf("name required")
	}
	if id == "" {
		id = s.IDGen.NewID("tenant")
	}
	t := domain.Tenant{ID: id, Name: name, Settings: map[string]any{}, CreatedAt: s.Clock.Now()}
	return t, s.Repo.CreateTenant(ctx, t)
}
