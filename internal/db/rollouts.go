package db

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
)


type Rollout struct {
    ID        string                 `json:"id"`
    Tenant    string                 `json:"tenant"`
    Artifact  string                 `json:"artifact"`
    Channel   string                 `json:"channel"`
    Selector  map[string]string      `json:"selector"` 
    Waves     int                    `json:"waves"`
    Status    string                 `json:"status"`   
    CreatedAt time.Time              `json:"created_at"`

    // PolicyID optionally references a deployment policy (see policies.go) that
    // defines scheduling rules for this rollout. If empty, environment
    // variables (e.g. XDP47_SCHED_REQUIRE_OK) are used instead.
    PolicyID  string                 `json:"policy_id,omitempty"`
}


func (s *Store) MigrateRollouts(ctx context.Context) error {
    if s == nil || !s.Enabled { return fmt.Errorf("store disabled") }
    sql := `
    CREATE TABLE IF NOT EXISTS rollouts (
        id TEXT PRIMARY KEY,
        tenant TEXT NOT NULL,
        artifact TEXT,
        channel TEXT,
        selector JSONB,
        waves INT,
        status TEXT,
        created_at TIMESTAMPTZ DEFAULT now()
    );
    CREATE INDEX IF NOT EXISTS idx_rollouts_tenant ON rollouts(tenant);
    ALTER TABLE rollouts ADD COLUMN IF NOT EXISTS policy_id TEXT;
    CREATE INDEX IF NOT EXISTS idx_rollouts_policy ON rollouts(policy_id);
    `
    _, err := s.pool.Exec(ctx, sql)
    return err
}

func (s *Store) CreateRollout(ctx context.Context, r Rollout) error {
    if s == nil || !s.Enabled { return fmt.Errorf("store disabled") }
    sel, _ := json.Marshal(r.Selector)
    _, err := s.pool.Exec(ctx, `
        INSERT INTO rollouts (id, tenant, artifact, channel, selector, waves, status, created_at, policy_id)
        VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE($8, now()),$9);
    `, r.ID, r.Tenant, r.Artifact, r.Channel, sel, r.Waves, r.Status, r.CreatedAt, r.PolicyID)
    return err
}

func (s *Store) ListRollouts(ctx context.Context, tenant string) ([]Rollout, error) {
    if s == nil || !s.Enabled { return nil, fmt.Errorf("store disabled") }
    rows, err := s.pool.Query(ctx, `
        SELECT id, tenant, artifact, channel, selector, waves, status, created_at, policy_id
        FROM rollouts
        WHERE ($1 = '' OR tenant = $1)
        ORDER BY created_at DESC, id ASC;
    `, tenant)
    if err != nil { return nil, err }
    defer rows.Close()
    var out []Rollout
    for rows.Next() {
        var r Rollout
        var sel []byte
        if err := rows.Scan(&r.ID, &r.Tenant, &r.Artifact, &r.Channel, &sel, &r.Waves, &r.Status, &r.CreatedAt, &r.PolicyID); err != nil { return nil, err }
        if sel != nil { _ = json.Unmarshal(sel, &r.Selector) }
        out = append(out, r)
    }
    return out, rows.Err()
}
