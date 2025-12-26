package domain

import "time"

// Core domain models. These mirror the existing aggregates but live here so
// transport or storage details can vary without touching the business layer.

type Device struct {
	ID        string            `json:"id"`
	Tenant    string            `json:"tenant"`
	Labels    map[string]string `json:"labels"`
	Location  string            `json:"location"`
	Version   string            `json:"version"`
	Channel   string            `json:"channel"`
	Status    string            `json:"status"`
	LastSeen  time.Time         `json:"last_seen"`
	CreatedAt time.Time         `json:"created_at"`
}

type Rollout struct {
	ID        string            `json:"id"`
	Tenant    string            `json:"tenant"`
	Artifact  string            `json:"artifact"`
	Channel   string            `json:"channel"`
	Selector  map[string]string `json:"selector"`
	Waves     int               `json:"waves"`
	Status    string            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	Finished  *time.Time        `json:"finished_at,omitempty"`
	PolicyID  string            `json:"policy_id,omitempty"`
}

type RolloutRun struct {
	ID         string     `json:"id"`
	RolloutID  string     `json:"rollout_id"`
	WaveIndex  int        `json:"wave_index"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type Policy struct {
	ID                  string    `json:"id"`
	Tenant              string    `json:"tenant"`
	Name                string    `json:"name"`
	RequireOK           bool      `json:"require_ok"`
	SkipOffline         bool      `json:"skip_offline"`
	GraceSeconds        int       `json:"grace_seconds"`
	MinSuccessRatio     float64   `json:"min_success_ratio"`
	MaxFailuresPerWave  int       `json:"max_failures_per_wave"`
	AbortOnZeroEligible bool      `json:"abort_on_zero_eligible"`
	CreatedAt           time.Time `json:"created_at"`
}

type Artifact struct {
	ID        string                 `json:"id"`
	Tenant    string                 `json:"tenant"`
	URI       string                 `json:"uri"`
	Type      string                 `json:"type"`
	Version   string                 `json:"version"`
	SHA256    string                 `json:"sha256"`
	Signature string                 `json:"signature"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
}

type Tenant struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Settings  map[string]any `json:"settings"`
	CreatedAt time.Time      `json:"created_at"`
}

type ApiToken struct {
	ID        string    `json:"id"`
	Tenant    string    `json:"tenant"`
	Name      string    `json:"name"`
	Scopes    []string  `json:"scopes"`
	CreatedAt time.Time `json:"created_at"`
}
