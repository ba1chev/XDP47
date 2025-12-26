package domain

import (
	"context"
	"time"
)

// Service interfaces wrap business use-cases. Implementations orchestrate
// repositories, scheduler and supporting ports.

type DeviceService interface {
	List(ctx context.Context) ([]Device, error)
	Claim(ctx context.Context, in ClaimInput) (Device, error)
	Heartbeat(ctx context.Context, in HeartbeatInput) error
}

type RolloutService interface {
	List(ctx context.Context, tenant string) ([]Rollout, error)
	Create(ctx context.Context, in CreateRolloutInput) (Rollout, error)
	Start(ctx context.Context, id string) (context.CancelFunc, error)
	Retry(ctx context.Context, id string) (Rollout, context.CancelFunc, error)
	Abort(ctx context.Context, id string) error
	Simulate(ctx context.Context, id string, waves int) ([]WavePlan, int, error)
	Runs(ctx context.Context, id string) ([]RolloutRun, error)
}

type ArtifactService interface {
	List(ctx context.Context, tenant string) ([]Artifact, error)
	Create(ctx context.Context, in CreateArtifactInput) (Artifact, error)
	Get(ctx context.Context, id string) (Artifact, error)
}

type PolicyService interface {
	List(ctx context.Context, tenant string) ([]Policy, error)
	Get(ctx context.Context, id string) (Policy, error)
	Create(ctx context.Context, in CreatePolicyInput) (Policy, error)
}

type TenantService interface {
	List(ctx context.Context) ([]Tenant, error)
	Create(ctx context.Context, name string, id string) (Tenant, error)
}

type TokenService interface {
	List(ctx context.Context, tenant string) ([]ApiToken, error)
	Create(ctx context.Context, in CreateTokenInput) (ApiToken, error)
	Find(ctx context.Context, raw string) (ApiToken, error)
}

// DTOs

type ClaimInput struct {
	Tenant   string
	Labels   map[string]interface{}
	Location string
	Version  string
	Channel  string
}

type HeartbeatInput struct {
	DeviceID string
	Status   string
	TS       *time.Time
}

type CreateRolloutInput struct {
	Tenant   string
	Artifact string
	Channel  string
	Selector map[string]string
	Waves    int
	PolicyID string
}

type WavePlan struct {
	Index     int
	DeviceIDs []string
}

type CreateArtifactInput struct {
	Tenant    string
	URI       string
	Type      string
	Version   string
	SHA256    string
	Signature string
	Metadata  map[string]interface{}
}

type CreatePolicyInput struct {
	Tenant              string
	Name                string
	RequireOK           *bool
	SkipOffline         *bool
	GraceSeconds        *int
	MinSuccessRatio     *float64
	MaxFailuresPerWave  *int
	AbortOnZeroEligible *bool
}

type CreateTokenInput struct {
	ID     string
	Tenant string
	Name   string
	Scopes []string
}
