package db

import (
    "context"
    "encoding/json"
    "time"
)


func (s *Store) MigrateScheduler(ctx context.Context) error {
    if s == nil || !s.Enabled {
        return nil
    }
    sql := `
CREATE TABLE IF NOT EXISTS rollout_runs (
    id          TEXT PRIMARY KEY,
    rollout_id  TEXT NOT NULL REFERENCES rollouts(id) ON DELETE CASCADE,
    wave_index  INT  NOT NULL,
    status      TEXT NOT NULL,
    started_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at TIMESTAMPTZ NULL
);
CREATE INDEX IF NOT EXISTS idx_rollout_runs_ro ON rollout_runs(rollout_id);
CREATE INDEX IF NOT EXISTS idx_rollout_runs_ro_wave ON rollout_runs(rollout_id, wave_index);
`
    _, err := s.pool.Exec(ctx, sql)
    return err
}


func (s *Store) GetRollout(ctx context.Context, id string) (Rollout, error) {
    var out Rollout
    if s == nil || !s.Enabled {
        return out, ErrStoreDisabled
    }
    var selBytes []byte
    // Query selects policy_id as the last column to map into out.PolicyID.  If
    // policy_id is NULL, Scan will assign an empty string.
    err := s.pool.QueryRow(ctx, `
        SELECT id, tenant, artifact, channel, selector, waves, status, created_at, policy_id
        FROM rollouts
        WHERE id = $1
    `, id).Scan(
        &out.ID, &out.Tenant, &out.Artifact, &out.Channel,
        &selBytes, &out.Waves, &out.Status, &out.CreatedAt, &out.PolicyID,
    )
    if err != nil {
        return Rollout{}, err
    }
    if len(selBytes) > 0 {
        _ = json.Unmarshal(selBytes, &out.Selector)
    } else if out.Selector == nil {
        out.Selector = map[string]string{}
    }
    return out, nil
}


var ErrStoreDisabled = &storeDisabledError{}

type storeDisabledError struct{}

func (*storeDisabledError) Error() string { return "store disabled" }


func timePtr(t time.Time) *time.Time { return &t }