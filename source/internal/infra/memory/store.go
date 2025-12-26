package memory

import (
	"context"
	"errors"
	"sync"
	"time"

	domain "github.com/example/xdp47/internal/domain"
)

// Store provides in-memory repositories implementing the domain interfaces.
// It is intended for dev/demo mode and unit tests.
type Store struct {
	mu        sync.RWMutex
	devices   map[string]domain.Device
	rollouts  map[string]domain.Rollout
	runs      map[string][]domain.RolloutRun
	policies  map[string]domain.Policy
	artifacts map[string]domain.Artifact
	tenants   map[string]domain.Tenant
	tokens    map[string]domain.ApiToken
}

func New() *Store {
	return &Store{
		devices:   map[string]domain.Device{},
		rollouts:  map[string]domain.Rollout{},
		runs:      map[string][]domain.RolloutRun{},
		policies:  map[string]domain.Policy{},
		artifacts: map[string]domain.Artifact{},
		tenants:   map[string]domain.Tenant{},
		tokens:    map[string]domain.ApiToken{},
	}
}

// DeviceRepo

func (s *Store) ListDevices(ctx context.Context) ([]domain.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Device, 0, len(s.devices))
	for _, d := range s.devices {
		out = append(out, d)
	}
	return out, nil
}

func (s *Store) UpsertDevice(ctx context.Context, d domain.Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[d.ID] = d
	return nil
}

func (s *Store) UpdateHeartbeat(ctx context.Context, id, status string, ts time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[id]
	if !ok {
		return errors.New("not found")
	}
	d.Status = status
	d.LastSeen = ts
	s.devices[id] = d
	return nil
}

func (s *Store) ApplyVersionChannel(ctx context.Context, deviceID, version, channel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[deviceID]
	if !ok {
		return errors.New("not found")
	}
	d.Version = version
	d.Channel = channel
	s.devices[deviceID] = d
	return nil
}

func (s *Store) FilterDevicesBySelector(ctx context.Context, tenant string, selector map[string]string) ([]domain.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Device
	for _, d := range s.devices {
		if tenant != "" && d.Tenant != tenant {
			continue
		}
		match := true
		for k, v := range selector {
			if d.Labels[k] != v {
				match = false
				break
			}
		}
		if match {
			out = append(out, d)
		}
	}
	return out, nil
}

// RolloutRepo

func (s *Store) ListRollouts(ctx context.Context, tenant string) ([]domain.Rollout, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Rollout
	for _, r := range s.rollouts {
		if tenant == "" || r.Tenant == tenant {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Store) GetRollout(ctx context.Context, id string) (domain.Rollout, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rollouts[id]
	if !ok {
		return domain.Rollout{}, errors.New("not found")
	}
	return r, nil
}

func (s *Store) CreateRollout(ctx context.Context, r domain.Rollout) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rollouts[r.ID] = r
	return nil
}

func (s *Store) UpdateRolloutStatus(ctx context.Context, id string, status string, finishedAt *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rollouts[id]
	if !ok {
		return errors.New("not found")
	}
	r.Status = status
	if finishedAt != nil {
		r.Finished = finishedAt
	}
	s.rollouts[id] = r
	return nil
}

func (s *Store) InsertRolloutRun(ctx context.Context, runID, rolloutID string, waveIndex int, status string, startedAt *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if startedAt != nil {
		now = *startedAt
	}
	s.runs[rolloutID] = append(s.runs[rolloutID], domain.RolloutRun{
		ID:        runID,
		RolloutID: rolloutID,
		WaveIndex: waveIndex,
		Status:    status,
		StartedAt: now,
	})
	return nil
}

func (s *Store) CompleteRolloutRun(ctx context.Context, runID, status string, finished time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for roID, runs := range s.runs {
		for i, r := range runs {
			if r.ID == runID {
				r.Status = status
				r.FinishedAt = &finished
				runs[i] = r
				s.runs[roID] = runs
				return nil
			}
		}
	}
	return errors.New("not found")
}

func (s *Store) ListRolloutRuns(ctx context.Context, rolloutID string) ([]domain.RolloutRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.RolloutRun(nil), s.runs[rolloutID]...), nil
}

// PolicyRepo

func (s *Store) ListPolicies(ctx context.Context, tenant string) ([]domain.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Policy
	for _, p := range s.policies {
		if tenant == "" || p.Tenant == tenant {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *Store) GetPolicy(ctx context.Context, id string) (domain.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	if !ok {
		return domain.Policy{}, errors.New("not found")
	}
	return p, nil
}

func (s *Store) CreatePolicy(ctx context.Context, p domain.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.policies[p.ID] = p
	return nil
}

// ArtifactRepo

func (s *Store) ListArtifacts(ctx context.Context, tenant string) ([]domain.Artifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Artifact
	for _, a := range s.artifacts {
		if tenant == "" || a.Tenant == tenant {
			out = append(out, a)
		}
	}
	return out, nil
}

func (s *Store) GetArtifact(ctx context.Context, id string) (domain.Artifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.artifacts[id]
	if !ok {
		return domain.Artifact{}, errors.New("not found")
	}
	return a, nil
}

func (s *Store) CreateArtifact(ctx context.Context, a domain.Artifact) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.artifacts[a.ID] = a
	return nil
}

// TenantRepo

func (s *Store) ListTenants(ctx context.Context) ([]domain.Tenant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Tenant
	for _, t := range s.tenants {
		out = append(out, t)
	}
	return out, nil
}

func (s *Store) CreateTenant(ctx context.Context, t domain.Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tenants[t.ID] = t
	return nil
}

func (s *Store) HasTenant(ctx context.Context, id string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.tenants[id]
	return ok, nil
}

// TokenRepo

func (s *Store) ListTokens(ctx context.Context, tenant string) ([]domain.ApiToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.ApiToken
	for _, t := range s.tokens {
		if tenant == "" || t.Tenant == tenant {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *Store) CreateTokenHashed(ctx context.Context, raw string, tok domain.ApiToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// In memory we just store the raw token value as ID hash-equivalent.
	if tok.ID == "" {
		tok.ID = raw
	}
	s.tokens[tok.ID] = tok
	return nil
}

func (s *Store) FindToken(ctx context.Context, id string) (domain.ApiToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tokens[id]
	if !ok {
		return domain.ApiToken{}, errors.New("not found")
	}
	return t, nil
}
