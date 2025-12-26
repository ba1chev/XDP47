package domain

import (
	"context"
	"time"
)

// Clock provides time abstraction for testability.
type Clock interface {
	Now() time.Time
}

// IDGenerator yields unique identifiers for aggregates.
type IDGenerator interface {
	NewID(prefix string) string
}

// Logger is a minimal logging abstraction to decouple from log.Printf.
type Logger interface {
	Infof(string, ...any)
	Errorf(string, ...any)
}

// Repository interfaces isolate storage details.
type DeviceRepo interface {
	ListDevices(ctx context.Context) ([]Device, error)
	UpsertDevice(ctx context.Context, d Device) error
	UpdateHeartbeat(ctx context.Context, id, status string, ts time.Time) error
	ApplyVersionChannel(ctx context.Context, deviceID, version, channel string) error
	FilterDevicesBySelector(ctx context.Context, tenant string, selector map[string]string) ([]Device, error)
}

type RolloutRepo interface {
	ListRollouts(ctx context.Context, tenant string) ([]Rollout, error)
	GetRollout(ctx context.Context, id string) (Rollout, error)
	CreateRollout(ctx context.Context, r Rollout) error
	UpdateRolloutStatus(ctx context.Context, id string, status string, finishedAt *time.Time) error
	InsertRolloutRun(ctx context.Context, runID, rolloutID string, waveIndex int, status string, startedAt *time.Time) error
	CompleteRolloutRun(ctx context.Context, runID, status string, finished time.Time) error
	ListRolloutRuns(ctx context.Context, rolloutID string) ([]RolloutRun, error)
}

type PolicyRepo interface {
	ListPolicies(ctx context.Context, tenant string) ([]Policy, error)
	GetPolicy(ctx context.Context, id string) (Policy, error)
	CreatePolicy(ctx context.Context, p Policy) error
}

type ArtifactRepo interface {
	ListArtifacts(ctx context.Context, tenant string) ([]Artifact, error)
	GetArtifact(ctx context.Context, id string) (Artifact, error)
	CreateArtifact(ctx context.Context, a Artifact) error
}

type TenantRepo interface {
	ListTenants(ctx context.Context) ([]Tenant, error)
	CreateTenant(ctx context.Context, t Tenant) error
	HasTenant(ctx context.Context, id string) (bool, error)
}

type TokenRepo interface {
	ListTokens(ctx context.Context, tenant string) ([]ApiToken, error)
	CreateTokenHashed(ctx context.Context, raw string, tok ApiToken) error
	FindToken(ctx context.Context, id string) (ApiToken, error)
}

// Scheduler is the domain-level contract for running rollouts.
type Scheduler interface {
	Start(ctx context.Context, rollout Rollout, opt SchedulerOptions) error
}

type SchedulerOptions struct {
	WaveInterval        time.Duration
	HeartbeatGrace      time.Duration
	RequireOK           bool
	SkipOffline         bool
	MinSuccessRatio     float64
	MaxFailuresPerWave  int
	AbortOnZeroEligible bool
}
