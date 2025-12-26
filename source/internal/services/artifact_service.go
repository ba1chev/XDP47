package services

import (
	"context"
	"fmt"

	domain "github.com/example/xdp47/internal/domain"
)

type ArtifactService struct {
	Repo  domain.ArtifactRepo
	Clock domain.Clock
	IDGen domain.IDGenerator
}

func NewArtifactService(repo domain.ArtifactRepo, clk domain.Clock, ids domain.IDGenerator) *ArtifactService {
	return &ArtifactService{Repo: repo, Clock: clk, IDGen: ids}
}

func (s *ArtifactService) List(ctx context.Context, tenant string) ([]domain.Artifact, error) {
	return s.Repo.ListArtifacts(ctx, tenant)
}

func (s *ArtifactService) Create(ctx context.Context, in domain.CreateArtifactInput) (domain.Artifact, error) {
	if in.Tenant == "" || in.URI == "" || in.SHA256 == "" {
		return domain.Artifact{}, fmt.Errorf("tenant, uri, sha256 required")
	}
	a := domain.Artifact{
		ID:        s.IDGen.NewID("art"),
		Tenant:    in.Tenant,
		URI:       in.URI,
		Type:      in.Type,
		Version:   in.Version,
		SHA256:    in.SHA256,
		Signature: in.Signature,
		Metadata:  in.Metadata,
		CreatedAt: s.Clock.Now(),
	}
	return a, s.Repo.CreateArtifact(ctx, a)
}

func (s *ArtifactService) Get(ctx context.Context, id string) (domain.Artifact, error) {
	if id == "" {
		return domain.Artifact{}, fmt.Errorf("id required")
	}
	return s.Repo.GetArtifact(ctx, id)
}
