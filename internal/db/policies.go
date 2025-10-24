package db

import (
    "context"
    "errors"
    "time"
)

// Policy represents a rollout policy (deployment policy) that defines various
// gating parameters for the rollout scheduler. It is scoped to a tenant and
// includes a human-friendly name and a set of boolean/numeric flags that
// influence scheduling decisions, such as whether to require all devices be
// "ok", whether to skip offline devices, how long a device may be offline
// (grace period), what minimum success ratio must be achieved in a wave, how
// many failures are allowed per wave, and whether to abort on zero eligible
// devices. CreatedAt records the creation timestamp.
type Policy struct {
    ID                 string    `json:"id"`
    Tenant             string    `json:"tenant"`
    Name               string    `json:"name"`
    RequireOK          bool      `json:"require_ok"`
    SkipOffline        bool      `json:"skip_offline"`
    GraceSeconds       int       `json:"grace_seconds"`
    MinSuccessRatio    float64   `json:"min_success_ratio"`
    MaxFailuresPerWave int       `json:"max_failures_per_wave"`
    AbortOnZeroEligible bool     `json:"abort_on_zero_eligible"`
    CreatedAt          time.Time `json:"created_at"`
}

// MigratePolicies creates the policies table if it does not already exist.
// The table stores the policy configuration and is indexed by tenant for
// efficient filtering. It returns an error if the store is disabled or the
// migration fails.
func (s *Store) MigratePolicies(ctx context.Context) error {
    if s == nil || !s.Enabled {
        return errors.New("store disabled")
    }
    sql := `
    CREATE TABLE IF NOT EXISTS policies (
        id TEXT PRIMARY KEY,
        tenant TEXT NOT NULL,
        name TEXT NOT NULL,
        require_ok BOOLEAN NOT NULL DEFAULT TRUE,
        skip_offline BOOLEAN NOT NULL DEFAULT FALSE,
        grace_seconds INT NOT NULL DEFAULT 90,
        min_success_ratio REAL NOT NULL DEFAULT 0.8,
        max_failures_per_wave INT NOT NULL DEFAULT 0,
        abort_on_zero_eligible BOOLEAN NOT NULL DEFAULT TRUE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );
    CREATE INDEX IF NOT EXISTS idx_policies_tenant ON policies(tenant);
    `
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()
    _, err := s.pool.Exec(ctx, sql)
    return err
}

// CreatePolicy inserts a new policy into the database. The caller must
// populate ID, Tenant and Name. Other fields may be left at their zero
// values; defaults will be applied by the table definition. If CreatedAt
// is zero, the current time will be used. Returns an error on failure.
func (s *Store) CreatePolicy(ctx context.Context, p Policy) error {
    if s == nil || !s.Enabled {
        return errors.New("store disabled")
    }
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    _, err := s.pool.Exec(ctx, `
        INSERT INTO policies (id, tenant, name, require_ok, skip_offline, grace_seconds, min_success_ratio, max_failures_per_wave, abort_on_zero_eligible, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,COALESCE($10, now()));
    `,
        p.ID, p.Tenant, p.Name, p.RequireOK, p.SkipOffline, p.GraceSeconds,
        p.MinSuccessRatio, p.MaxFailuresPerWave, p.AbortOnZeroEligible, p.CreatedAt)
    return err
}

// ListPolicies returns all policies for a tenant. If tenant is empty, returns
// policies across all tenants. Results are ordered newest first, then by ID.
func (s *Store) ListPolicies(ctx context.Context, tenant string) ([]Policy, error) {
    if s == nil || !s.Enabled {
        return nil, errors.New("store disabled")
    }
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    rows, err := s.pool.Query(ctx, `
        SELECT id, tenant, name, require_ok, skip_offline, grace_seconds,
               min_success_ratio, max_failures_per_wave, abort_on_zero_eligible,
               created_at
        FROM policies
        WHERE ($1 = '' OR tenant = $1)
        ORDER BY created_at DESC, id ASC;
    `, tenant)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []Policy
    for rows.Next() {
        var p Policy
        if err := rows.Scan(&p.ID, &p.Tenant, &p.Name, &p.RequireOK, &p.SkipOffline,
            &p.GraceSeconds, &p.MinSuccessRatio, &p.MaxFailuresPerWave,
            &p.AbortOnZeroEligible, &p.CreatedAt); err != nil {
            return nil, err
        }
        out = append(out, p)
    }
    return out, rows.Err()
}

// GetPolicy returns a single policy by id. If not found, an error is
// returned. If the store is disabled, an error is returned. No default
// values are applied here; the values reflect exactly what's stored in DB.
func (s *Store) GetPolicy(ctx context.Context, id string) (Policy, error) {
    var p Policy
    if s == nil || !s.Enabled {
        return p, errors.New("store disabled")
    }
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    err := s.pool.QueryRow(ctx, `
        SELECT id, tenant, name, require_ok, skip_offline, grace_seconds,
               min_success_ratio, max_failures_per_wave, abort_on_zero_eligible,
               created_at
        FROM policies WHERE id = $1
    `, id).Scan(&p.ID, &p.Tenant, &p.Name, &p.RequireOK, &p.SkipOffline,
        &p.GraceSeconds, &p.MinSuccessRatio, &p.MaxFailuresPerWave,
        &p.AbortOnZeroEligible, &p.CreatedAt)
    if err != nil {
        return Policy{}, err
    }
    return p, nil
}