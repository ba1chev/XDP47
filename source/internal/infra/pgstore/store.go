package pgstore

import (
	"context"
	"fmt"
	"time"

	xdb "github.com/example/xdp47/internal/db"
	domain "github.com/example/xdp47/internal/domain"
)

// Store is an adapter that wraps the existing PostgreSQL store to satisfy
// domain repository interfaces. It performs thin mapping between domain types
// and the db structs without altering behaviour.
type Store struct {
	DB *xdb.Store
}

func New(store *xdb.Store) *Store {
	return &Store{DB: store}
}

func (s *Store) ensure() error {
	if s == nil || s.DB == nil || !s.DB.Enabled {
		return fmt.Errorf("store disabled")
	}
	return nil
}

// DeviceRepo

func (s *Store) ListDevices(ctx context.Context) ([]domain.Device, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Device, 0, len(rows))
	for _, d := range rows {
		out = append(out, domain.Device{
			ID:        d.ID,
			Tenant:    d.Tenant,
			Labels:    d.Labels,
			Location:  d.Location,
			Version:   d.Version,
			Channel:   d.Channel,
			Status:    d.Status,
			LastSeen:  d.LastSeen,
			CreatedAt: d.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) UpsertDevice(ctx context.Context, d domain.Device) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.UpsertDevice(ctx, xdb.Device{
		ID:        d.ID,
		Tenant:    d.Tenant,
		Labels:    d.Labels,
		Location:  d.Location,
		Version:   d.Version,
		Channel:   d.Channel,
		Status:    d.Status,
		LastSeen:  d.LastSeen,
		CreatedAt: d.CreatedAt,
	})
}

func (s *Store) UpdateHeartbeat(ctx context.Context, id, status string, ts time.Time) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.UpdateHeartbeat(ctx, id, status, ts)
}

func (s *Store) ApplyVersionChannel(ctx context.Context, deviceID, version, channel string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.ApplyVersionChannel(ctx, deviceID, version, channel)
}

func (s *Store) FilterDevicesBySelector(ctx context.Context, tenant string, selector map[string]string) ([]domain.Device, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.FilterDevicesBySelector(ctx, tenant, selector)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Device, 0, len(rows))
	for _, d := range rows {
		out = append(out, domain.Device{
			ID:        d.ID,
			Tenant:    d.Tenant,
			Labels:    d.Labels,
			Location:  d.Location,
			Version:   d.Version,
			Channel:   d.Channel,
			Status:    d.Status,
			LastSeen:  d.LastSeen,
			CreatedAt: d.CreatedAt,
		})
	}
	return out, nil
}

// RolloutRepo

func (s *Store) ListRollouts(ctx context.Context, tenant string) ([]domain.Rollout, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListRollouts(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Rollout, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Rollout{
			ID:        r.ID,
			Tenant:    r.Tenant,
			Artifact:  r.Artifact,
			Channel:   r.Channel,
			Selector:  r.Selector,
			Waves:     r.Waves,
			Status:    r.Status,
			CreatedAt: r.CreatedAt,
			PolicyID:  r.PolicyID,
		})
	}
	return out, nil
}

func (s *Store) GetRollout(ctx context.Context, id string) (domain.Rollout, error) {
	if err := s.ensure(); err != nil {
		return domain.Rollout{}, err
	}
	r, err := s.DB.GetRollout(ctx, id)
	if err != nil {
		return domain.Rollout{}, err
	}
	return domain.Rollout{
		ID:        r.ID,
		Tenant:    r.Tenant,
		Artifact:  r.Artifact,
		Channel:   r.Channel,
		Selector:  r.Selector,
		Waves:     r.Waves,
		Status:    r.Status,
		CreatedAt: r.CreatedAt,
		PolicyID:  r.PolicyID,
	}, nil
}

func (s *Store) CreateRollout(ctx context.Context, r domain.Rollout) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CreateRollout(ctx, xdb.Rollout{
		ID:        r.ID,
		Tenant:    r.Tenant,
		Artifact:  r.Artifact,
		Channel:   r.Channel,
		Selector:  r.Selector,
		Waves:     r.Waves,
		Status:    r.Status,
		CreatedAt: r.CreatedAt,
		PolicyID:  r.PolicyID,
	})
}

func (s *Store) UpdateRolloutStatus(ctx context.Context, id string, status string, finishedAt *time.Time) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.UpdateRolloutStatus(ctx, id, status, finishedAt)
}

func (s *Store) InsertRolloutRun(ctx context.Context, runID, rolloutID string, waveIndex int, status string, startedAt *time.Time) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.InsertRolloutRun(ctx, runID, rolloutID, waveIndex, status, startedAt)
}

func (s *Store) CompleteRolloutRun(ctx context.Context, runID, status string, finished time.Time) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CompleteRolloutRun(ctx, runID, status, finished)
}

func (s *Store) ListRolloutRuns(ctx context.Context, rolloutID string) ([]domain.RolloutRun, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListRolloutRuns(ctx, rolloutID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RolloutRun, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.RolloutRun{
			RolloutID:  r.RolloutID,
			WaveIndex:  r.WaveIndex,
			Status:     r.Status,
			StartedAt:  r.StartedAt,
			FinishedAt: r.FinishedAt,
		})
	}
	return out, nil
}

// PolicyRepo

func (s *Store) ListPolicies(ctx context.Context, tenant string) ([]domain.Policy, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListPolicies(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Policy, 0, len(rows))
	for _, p := range rows {
		out = append(out, domain.Policy{
			ID:                  p.ID,
			Tenant:              p.Tenant,
			Name:                p.Name,
			RequireOK:           p.RequireOK,
			SkipOffline:         p.SkipOffline,
			GraceSeconds:        p.GraceSeconds,
			MinSuccessRatio:     p.MinSuccessRatio,
			MaxFailuresPerWave:  p.MaxFailuresPerWave,
			AbortOnZeroEligible: p.AbortOnZeroEligible,
			CreatedAt:           p.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) GetPolicy(ctx context.Context, id string) (domain.Policy, error) {
	if err := s.ensure(); err != nil {
		return domain.Policy{}, err
	}
	p, err := s.DB.GetPolicy(ctx, id)
	if err != nil {
		return domain.Policy{}, err
	}
	return domain.Policy{
		ID:                  p.ID,
		Tenant:              p.Tenant,
		Name:                p.Name,
		RequireOK:           p.RequireOK,
		SkipOffline:         p.SkipOffline,
		GraceSeconds:        p.GraceSeconds,
		MinSuccessRatio:     p.MinSuccessRatio,
		MaxFailuresPerWave:  p.MaxFailuresPerWave,
		AbortOnZeroEligible: p.AbortOnZeroEligible,
		CreatedAt:           p.CreatedAt,
	}, nil
}

func (s *Store) CreatePolicy(ctx context.Context, p domain.Policy) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CreatePolicy(ctx, xdb.Policy{
		ID:                  p.ID,
		Tenant:              p.Tenant,
		Name:                p.Name,
		RequireOK:           p.RequireOK,
		SkipOffline:         p.SkipOffline,
		GraceSeconds:        p.GraceSeconds,
		MinSuccessRatio:     p.MinSuccessRatio,
		MaxFailuresPerWave:  p.MaxFailuresPerWave,
		AbortOnZeroEligible: p.AbortOnZeroEligible,
		CreatedAt:           p.CreatedAt,
	})
}

// ArtifactRepo

func (s *Store) ListArtifacts(ctx context.Context, tenant string) ([]domain.Artifact, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListArtifacts(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Artifact, 0, len(rows))
	for _, a := range rows {
		out = append(out, domain.Artifact{
			ID:        a.ID,
			Tenant:    a.Tenant,
			URI:       a.URI,
			Type:      a.Type,
			Version:   a.Version,
			SHA256:    a.SHA256,
			Signature: a.Signature,
			Metadata:  a.Metadata,
			CreatedAt: a.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) GetArtifact(ctx context.Context, id string) (domain.Artifact, error) {
	if err := s.ensure(); err != nil {
		return domain.Artifact{}, err
	}
	a, err := s.DB.GetArtifact(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	return domain.Artifact{
		ID:        a.ID,
		Tenant:    a.Tenant,
		URI:       a.URI,
		Type:      a.Type,
		Version:   a.Version,
		SHA256:    a.SHA256,
		Signature: a.Signature,
		Metadata:  a.Metadata,
		CreatedAt: a.CreatedAt,
	}, nil
}

func (s *Store) CreateArtifact(ctx context.Context, a domain.Artifact) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CreateArtifact(ctx, xdb.Artifact{
		ID:        a.ID,
		Tenant:    a.Tenant,
		URI:       a.URI,
		Type:      a.Type,
		Version:   a.Version,
		SHA256:    a.SHA256,
		Signature: a.Signature,
		Metadata:  a.Metadata,
		CreatedAt: a.CreatedAt,
	})
}

// TenantRepo

func (s *Store) ListTenants(ctx context.Context) ([]domain.Tenant, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListTenants(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Tenant, 0, len(rows))
	for _, t := range rows {
		out = append(out, domain.Tenant{
			ID:        t.ID,
			Name:      t.Name,
			Settings:  t.Settings,
			CreatedAt: t.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) CreateTenant(ctx context.Context, t domain.Tenant) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CreateTenant(ctx, xdb.Tenant{
		ID:        t.ID,
		Name:      t.Name,
		Settings:  t.Settings,
		CreatedAt: t.CreatedAt,
	})
}

func (s *Store) HasTenant(ctx context.Context, id string) (bool, error) {
	if err := s.ensure(); err != nil {
		return false, err
	}
	return s.DB.HasTenant(ctx, id)
}

// TokenRepo

func (s *Store) ListTokens(ctx context.Context, tenant string) ([]domain.ApiToken, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	rows, err := s.DB.ListApiTokens(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ApiToken, 0, len(rows))
	for _, t := range rows {
		out = append(out, domain.ApiToken{
			ID:        t.ID,
			Tenant:    t.Tenant,
			Name:      t.Name,
			Scopes:    t.Scopes,
			CreatedAt: t.CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) CreateTokenHashed(ctx context.Context, raw string, tok domain.ApiToken) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.DB.CreateApiTokenHashed(ctx, raw, xdb.ApiToken{
		Tenant:    tok.Tenant,
		Name:      tok.Name,
		Scopes:    tok.Scopes,
		CreatedAt: tok.CreatedAt,
	})
}

func (s *Store) FindToken(ctx context.Context, id string) (domain.ApiToken, error) {
	if err := s.ensure(); err != nil {
		return domain.ApiToken{}, err
	}
	t, err := s.DB.FindToken(ctx, id)
	if err != nil {
		return domain.ApiToken{}, err
	}
	return domain.ApiToken{
		ID:        t.ID,
		Tenant:    t.Tenant,
		Name:      t.Name,
		Scopes:    t.Scopes,
		CreatedAt: t.CreatedAt,
	}, nil
}
