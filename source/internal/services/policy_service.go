package services

import (
	"context"
	"fmt"

	domain "github.com/example/xdp47/internal/domain"
)

type PolicyService struct {
	Repo  domain.PolicyRepo
	Clock domain.Clock
	IDGen domain.IDGenerator
}

func NewPolicyService(repo domain.PolicyRepo, clk domain.Clock, ids domain.IDGenerator) *PolicyService {
	return &PolicyService{Repo: repo, Clock: clk, IDGen: ids}
}

func (s *PolicyService) List(ctx context.Context, tenant string) ([]domain.Policy, error) {
	return s.Repo.ListPolicies(ctx, tenant)
}

func (s *PolicyService) Get(ctx context.Context, id string) (domain.Policy, error) {
	if id == "" {
		return domain.Policy{}, fmt.Errorf("id required")
	}
	return s.Repo.GetPolicy(ctx, id)
}

func (s *PolicyService) Create(ctx context.Context, in domain.CreatePolicyInput) (domain.Policy, error) {
	if in.Tenant == "" || in.Name == "" {
		return domain.Policy{}, fmt.Errorf("tenant and name required")
	}
	requireOK := true
	skipOffline := false
	grace := 90
	minRatio := 0.8
	maxFail := 0
	abortZero := true
	if in.RequireOK != nil {
		requireOK = *in.RequireOK
	}
	if in.SkipOffline != nil {
		skipOffline = *in.SkipOffline
	}
	if in.GraceSeconds != nil {
		grace = *in.GraceSeconds
	}
	if in.MinSuccessRatio != nil {
		minRatio = *in.MinSuccessRatio
	}
	if in.MaxFailuresPerWave != nil {
		maxFail = *in.MaxFailuresPerWave
	}
	if in.AbortOnZeroEligible != nil {
		abortZero = *in.AbortOnZeroEligible
	}
	p := domain.Policy{
		ID:                  s.IDGen.NewID("pol"),
		Tenant:              in.Tenant,
		Name:                in.Name,
		RequireOK:           requireOK,
		SkipOffline:         skipOffline,
		GraceSeconds:        grace,
		MinSuccessRatio:     minRatio,
		MaxFailuresPerWave:  maxFail,
		AbortOnZeroEligible: abortZero,
		CreatedAt:           s.Clock.Now(),
	}
	return p, s.Repo.CreatePolicy(ctx, p)
}
