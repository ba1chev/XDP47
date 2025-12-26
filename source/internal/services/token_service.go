package services

import (
	"context"
	"fmt"

	domain "github.com/example/xdp47/internal/domain"
)

type TokenService struct {
	Repo  domain.TokenRepo
	Clock domain.Clock
	IDGen domain.IDGenerator
}

func NewTokenService(repo domain.TokenRepo, clk domain.Clock, ids domain.IDGenerator) *TokenService {
	return &TokenService{Repo: repo, Clock: clk, IDGen: ids}
}

func (s *TokenService) List(ctx context.Context, tenant string) ([]domain.ApiToken, error) {
	return s.Repo.ListTokens(ctx, tenant)
}

func (s *TokenService) Create(ctx context.Context, in domain.CreateTokenInput) (domain.ApiToken, error) {
	if in.Tenant == "" || in.Name == "" {
		return domain.ApiToken{}, fmt.Errorf("tenant and name required")
	}
	id := in.ID
	if id == "" {
		id = s.IDGen.NewID("tok")
	}
	tok := domain.ApiToken{
		Tenant:    in.Tenant,
		Name:      in.Name,
		Scopes:    in.Scopes,
		CreatedAt: s.Clock.Now(),
	}
	if err := s.Repo.CreateTokenHashed(ctx, id, tok); err != nil {
		return domain.ApiToken{}, err
	}
	tok.ID = id
	return tok, nil
}

func (s *TokenService) Find(ctx context.Context, raw string) (domain.ApiToken, error) {
	if raw == "" {
		return domain.ApiToken{}, fmt.Errorf("token required")
	}
	return s.Repo.FindToken(ctx, raw)
}
